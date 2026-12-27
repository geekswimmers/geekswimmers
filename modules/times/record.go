package times

import (
	"errors"
	"fmt"
	"geekswimmers/modules/swimming"
	"geekswimmers/storage"
	"geekswimmers/utils"
	"strings"
	"time"
)

const (
	minRecordYear       = 1900
	maxRecordHolderSize = 200
)

// RecordValidationError is a violation of a business rule, with a message that can be shown to the user.
type RecordValidationError struct {
	Message string
}

func (e *RecordValidationError) Error() string {
	return e.Message
}

func invalidRecord(format string, args ...any) error {
	return &RecordValidationError{Message: fmt.Sprintf(format, args...)}
}

// AddRecord validates the record and adds it to its record set. Existing records are never changed, so they become
// the history of the definition. The holder is linked to a swimmer, which is created when it does not exist yet. Relays
// have many swimmers, so their holder is only a name. It returns a RecordValidationError when a business rule is violated.
func AddRecord(record *Record, db storage.Database) error {
	recordSet, err := FindRecordSet(record.RecordSet.ID, db)
	if err != nil {
		return fmt.Errorf("AddRecord.%w", err)
	}

	definition, err := getRecordDefinition(record.Definition.ID, db)
	if err != nil {
		return fmt.Errorf("AddRecord.%w", err)
	}

	if record.Swimmer.ID > 0 {
		swimmer, err := swimming.FindSwimmer(record.Swimmer.ID, db)
		if err != nil {
			return fmt.Errorf("AddRecord.%w", err)
		}
		record.Swimmer = swimmer
		record.Holder = strings.TrimSpace(swimmer.FirstName + " " + swimmer.LastName)
		if record.Holder == "" {
			return invalidRecord("The selected swimmer was not found.")
		}
	} else if !definition.IsRelay() {
		if err = linkSwimmerByName(record, definition.Gender, db); err != nil {
			return err
		}
	}

	existing, err := findRecordsByDefinition(*definition, *recordSet, db)
	if err != nil {
		return fmt.Errorf("AddRecord.%w", err)
	}

	if err = validateNewRecord(record, existing, time.Now()); err != nil {
		return err
	}

	if record.Swimmer.ID > 0 || definition.IsRelay() {
		err = insertRecord(record, db)
	} else {
		record.Swimmer.FirstName, record.Swimmer.LastName = splitName(record.Holder)
		if record.Swimmer.LastName == "" {
			return invalidRecord("The holder must have a first and a last name.")
		}
		err = insertRecordAndSwimmer(record, definition.Gender, db)
	}
	if err != nil {
		return fmt.Errorf("AddRecord.%w", err)
	}
	return nil
}

// linkSwimmerByName links the record to the existing swimmer with the name of the holder, if there is one.
func linkSwimmerByName(record *Record, gender string, db storage.Database) error {
	swimmers, err := swimming.FindSwimmersByFullName(normalizeName(record.Holder), gender, db)
	if err != nil {
		return fmt.Errorf("linkSwimmerByName.%w", err)
	}
	if len(swimmers) > 1 {
		return invalidRecord("There is more than one swimmer named %s. Please select one from the list.", record.Holder)
	}
	if len(swimmers) == 1 {
		record.Swimmer = swimmers[0]
		record.Holder = record.HolderName()
	}
	return nil
}

// splitName considers the first word as the first name and the others as the last name.
func splitName(name string) (string, string) {
	firstName, lastName, _ := strings.Cut(normalizeName(name), " ")
	return firstName, lastName
}

// validateNewRecord checks a new record against the existing ones of the same record set and definition.
func validateNewRecord(record *Record, existing []*Record, now time.Time) error {
	if record.HolderName() == "" {
		return invalidRecord("The holder is required.")
	}
	if len([]rune(record.Holder)) > maxRecordHolderSize {
		return invalidRecord("The holder cannot have more than %d characters.", maxRecordHolderSize)
	}
	if record.Time <= 0 {
		return invalidRecord("The time must be greater than zero.")
	}

	if (record.Month == nil) != (record.Year == nil) {
		return invalidRecord("The month and the year must be informed together.")
	}
	if record.Month != nil {
		if *record.Month < 1 || *record.Month > 12 {
			return invalidRecord("The month is invalid.")
		}
		if *record.Year < minRecordYear {
			return invalidRecord("The year cannot be before %d.", minRecordYear)
		}
		if recordPeriod(record) > int64(now.Year())*12+int64(now.Month()) {
			return invalidRecord("The month and the year cannot be in the future.")
		}
	}

	if len(existing) == 0 {
		return nil
	}

	if record.Month == nil {
		return invalidRecord("The month and the year are required because there is already a record for this event.")
	}

	for _, other := range existing {
		if record.Time == other.Time && isSameHolder(record, other) {
			return invalidRecord("%s already has a record with the time %s. The time can only be the same if the swimmer is different.",
				record.HolderName(), utils.FormatMilliseconds(record.Time))
		}
	}

	current := currentRecord(existing)
	currentTime := utils.FormatMilliseconds(current.Time)
	period, currentPeriod := recordPeriod(record), recordPeriod(current)

	if period < currentPeriod && record.Time < current.Time {
		return invalidRecord("A record older than the current one must have a time higher than or equal to %s.", currentTime)
	}
	if period > currentPeriod && record.Time > current.Time {
		if current.Year == nil {
			return invalidRecord("The current record has no date, so the new time must be lower than or equal to %s.", currentTime)
		}
		return invalidRecord("A record more recent than the current one must have a time lower than or equal to %s.", currentTime)
	}

	return nil
}

// currentRecord returns the record shown as the current one: the fastest and, if tied, the most recent.
func currentRecord(records []*Record) *Record {
	current := records[0]
	for _, record := range records[1:] {
		if record.Time != current.Time {
			if record.Time < current.Time {
				current = record
			}
			continue
		}

		if recordPeriod(record) > recordPeriod(current) {
			current = record
		}
	}
	return current
}

// recordPeriod returns a number to compare records by year and month. Missing values come before any other.
func recordPeriod(record *Record) int64 {
	period := int64(0)
	if record.Year != nil {
		period = *record.Year * 12
	}
	if record.Month != nil {
		period += *record.Month
	}
	return period
}

// isSameHolder compares the swimmers when both records have one, otherwise the names of the holders.
func isSameHolder(a, b *Record) bool {
	if a.Swimmer.ID > 0 && b.Swimmer.ID > 0 {
		return a.Swimmer.ID == b.Swimmer.ID
	}
	return strings.EqualFold(normalizeName(a.HolderName()), normalizeName(b.HolderName()))
}

func normalizeName(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

// IsRecordValidationError returns the validation error in the chain, if any.
func IsRecordValidationError(err error) (*RecordValidationError, bool) {
	var validationError *RecordValidationError
	ok := errors.As(err, &validationError)
	return validationError, ok
}
