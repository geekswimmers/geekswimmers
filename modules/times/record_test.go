package times

import (
	"geekswimmers/modules/swimming"
	"testing"
	"time"
)

func newTestRecord(id, swimmerID int64, holder string, milliseconds, month, year int64) *Record {
	record := &Record{ID: id, Swimmer: &swimming.Swimmer{ID: swimmerID}, Holder: holder, Time: milliseconds}
	if month > 0 {
		record.Month = &month
	}
	if year > 0 {
		record.Year = &year
	}
	return record
}

func TestValidateNewRecord(t *testing.T) {
	now := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	dated := []*Record{
		newTestRecord(1, 10, "Ann Lee", 32000, 3, 2015),
		newTestRecord(2, 20, "Bea Fox", 30000, 6, 2020),
	}
	undated := []*Record{newTestRecord(1, 0, "Ann Lee", 30000, 0, 0)}

	testCases := []struct {
		name     string
		record   *Record
		existing []*Record
		valid    bool
	}{
		{"older and slower", newTestRecord(0, 30, "Cat Ray", 31000, 5, 2020), dated, true},
		{"older and same time", newTestRecord(0, 30, "Cat Ray", 30000, 5, 2020), dated, true},
		{"older and faster", newTestRecord(0, 30, "Cat Ray", 29000, 5, 2020), dated, false},
		{"recent and faster", newTestRecord(0, 30, "Cat Ray", 29000, 7, 2020), dated, true},
		{"recent and faster by the same swimmer", newTestRecord(0, 20, "Bea Fox", 29000, 7, 2020), dated, true},
		{"recent and same time", newTestRecord(0, 30, "Cat Ray", 30000, 1, 2021), dated, true},
		{"recent and slower", newTestRecord(0, 30, "Cat Ray", 31000, 1, 2021), dated, false},
		{"same month and faster", newTestRecord(0, 30, "Cat Ray", 29000, 6, 2020), dated, true},
		{"same month and slower", newTestRecord(0, 30, "Cat Ray", 31000, 6, 2020), dated, true},
		{"same time and swimmer", newTestRecord(0, 20, "Bea Fox", 30000, 7, 2020), dated, false},
		{"same time and typed name", newTestRecord(0, 0, "bea  fox", 30000, 7, 2020), dated, false},
		{"same time and swimmer of a previous record", newTestRecord(0, 10, "Ann Lee", 32000, 3, 2015), dated, false},
		{"no month and year with a record", newTestRecord(0, 30, "Cat Ray", 29000, 0, 0), dated, false},
		{"no month and year without a record", newTestRecord(0, 30, "Cat Ray", 29000, 0, 0), nil, true},
		{"only the month", newTestRecord(0, 30, "Cat Ray", 29000, 7, 0), nil, false},
		{"only the year", newTestRecord(0, 30, "Cat Ray", 29000, 0, 2021), nil, false},
		{"current month", newTestRecord(0, 30, "Cat Ray", 29000, 12, 2026), dated, true},
		{"future", newTestRecord(0, 30, "Cat Ray", 29000, 1, 2027), dated, false},
		{"undated record and faster", newTestRecord(0, 30, "Cat Ray", 29000, 1, 2021), undated, true},
		{"undated record and slower", newTestRecord(0, 30, "Cat Ray", 31000, 1, 2021), undated, false},
		{"no holder", newTestRecord(0, 0, "", 29000, 1, 2021), dated, false},
		{"no time", newTestRecord(0, 30, "Cat Ray", 0, 1, 2021), nil, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateNewRecord(tc.record, tc.existing, now)
			if (err == nil) != tc.valid {
				t.Errorf("expected valid=%v, got error %v", tc.valid, err)
			}
		})
	}
}

func TestCurrentRecord(t *testing.T) {
	records := []*Record{
		newTestRecord(1, 1, "", 30000, 5, 2020),
		newTestRecord(2, 2, "", 30000, 0, 0),
		newTestRecord(3, 3, "", 30000, 2, 2021),
		newTestRecord(4, 4, "", 31000, 2, 2022),
	}
	if current := currentRecord(records); current.ID != 3 {
		t.Errorf("expected the record 3, got %d", current.ID)
	}
}

func TestSplitName(t *testing.T) {
	testCases := []struct {
		name      string
		firstName string
		lastName  string
	}{
		{"Ann Lee", "Ann", "Lee"},
		{"  Ann   Lee ", "Ann", "Lee"},
		{"Gabriela Soares Mendonca", "Gabriela", "Soares Mendonca"},
		{"Ann", "Ann", ""},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			firstName, lastName := splitName(tc.name)
			if firstName != tc.firstName || lastName != tc.lastName {
				t.Errorf("expected %q and %q, got %q and %q", tc.firstName, tc.lastName, firstName, lastName)
			}
		})
	}
}
