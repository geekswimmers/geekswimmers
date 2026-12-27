package times

import (
	"database/sql"
	"fmt"
	"geekswimmers/modules"
	"geekswimmers/modules/swimming"
	"geekswimmers/storage"
	"geekswimmers/utils"
	"log"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"time"
)

type BenchmarkController struct {
	DB               storage.Database
	BaseTemplateData *utils.BaseTemplateData
}

type StandardsController struct {
	DB               storage.Database
	BaseTemplateData *utils.BaseTemplateData
}

type RecordsController struct {
	DB               storage.Database
	BaseTemplateData *utils.BaseTemplateData
}

func (bc *BenchmarkController) BenchmarkTime(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), bc.BaseTemplateData)

	// Put all the fields in the session cookie
	fields := []string{"jurisdiction", "birthDate", "gender", "course", "event", "minute", "second", "millisecond"}
	for _, field := range fields {
		if err := storage.AddSessionEntry(res, req, "profile", field, req.URL.Query().Get(field)); err != nil {
			log.Printf("storage.%v", err)
		}
	}

	jurisdictionId, _ := strconv.ParseInt(req.URL.Query().Get("jurisdiction"), 10, 64)
	birthDate, _ := time.Parse("2006-01-02", req.URL.Query().Get("birthDate"))
	gender := req.URL.Query().Get("gender")
	course := req.URL.Query().Get("course")
	event := strings.Split(req.URL.Query().Get("event"), "-")
	minute, _ := strconv.Atoi(req.URL.Query().Get("minute"))
	second, _ := strconv.Atoi(req.URL.Query().Get("second"))
	millisecond, _ := strconv.Atoi(req.URL.Query().Get("millisecond"))
	swimmerTime := utils.ToMilliseconds(minute, second, millisecond)

	ctx["Course"] = course
	ctx["FormatedTime"] = utils.FormatTime(minute, second, millisecond)

	// Separate the event into distance and stroke
	distance, _ := strconv.ParseInt(event[0], 10, 64)
	style := event[1]

	ctx["Distance"] = distance
	ctx["Style"] = style

	jurisdiction := &swimming.Jurisdiction{
		ID: sql.NullInt64{
			Int64: jurisdictionId,
			Valid: true,
		},
	}

	swimmer := &swimming.Swimmer{
		BirthDate: sql.NullTime{
			Time:  birthDate,
			Valid: true,
		},
		Gender: sql.NullString{
			String: gender,
			Valid:  true,
		},
	}

	// Time standards
	// Time standards related to meets
	meets, err := FindMeetsWithTimeStandardByJurisdiction(jurisdiction.ID.Int64, bc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	var foundMeets []*Meet
	for _, meet := range meets {
		meet.Age = swimmer.AgeAt(meet.AgeDate)
		searchAge := meet.Age

		if !meet.MinAgeEnforced && meet.TimeStandard.MinAgeTime != nil && meet.Age < *meet.TimeStandard.MinAgeTime {
			searchAge = *meet.TimeStandard.MinAgeTime
		} else if meet.MinAgeEnforced && meet.Age < *meet.TimeStandard.MinAgeTime {
			continue
		}

		if !meet.MaxAgeEnforced && meet.TimeStandard.MaxAgeTime != nil && meet.Age > *meet.TimeStandard.MaxAgeTime {
			searchAge = *meet.TimeStandard.MaxAgeTime
		} else if meet.MaxAgeEnforced && meet.Age > *meet.TimeStandard.MaxAgeTime {
			continue
		}

		standardDefinition := StandardDefinition{
			Age:      sql.NullInt64{Int64: searchAge, Valid: true},
			Gender:   gender,
			Course:   course,
			Style:    style,
			Distance: distance,
		}

		standardTimeExample := StandardTime{
			TimeStandard: meet.TimeStandard,
			Definition:   standardDefinition,
		}

		standardTime, err := GetStandardTimeMeetByExample(standardTimeExample, bc.DB)
		if err != nil {
			log.Printf("times.%v", err)
		}

		if standardTime.Standard > 0 {
			standardTime.Difference = swimmerTime - standardTime.Standard

			if swimmerTime <= standardTime.Standard {
				standardTime.Percentage = 100
			} else {
				standardTime.Percentage = (standardTime.Standard * 100) / swimmerTime
			}
			meet.StandardTime = *standardTime
			foundMeets = append(foundMeets, meet)
		}
	}

	sort.SliceStable(foundMeets, func(i, j int) bool {
		return foundMeets[i].StandardTime.Difference < foundMeets[j].StandardTime.Difference
	})

	ctx["Meets"] = foundMeets

	// Time standards without meets

	// Records
	recordExample := RecordDefinition{
		Age:      swimmer.AgeAt(time.Now()),
		Gender:   gender,
		Course:   course,
		Style:    style,
		Distance: distance,
	}

	records, err := FindRecordsByExample(recordExample, bc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	for _, record := range records {
		record.Difference = swimmerTime - record.Time

		if swimmerTime <= record.Time {
			record.Percentage = 100
		} else {
			record.Percentage = (record.Time * 100) / swimmerTime
		}
	}

	ctx["Records"] = records

	// Response
	html := utils.GetTemplateWithFunctions("base", "benchmark", template.FuncMap{
		"Title":              utils.Title,
		"FormatMilliseconds": utils.FormatMilliseconds,
		"Abs":                utils.Abs,
		"Lowercase":          utils.Lowercase,
	})

	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.BenchmarkTime: %v", err)
	}
}

func (sc *StandardsController) TimeStandardsView(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), sc.BaseTemplateData)

	jurisdictionID, _ := strconv.ParseInt(req.URL.Query().Get("jurisdiction"), 10, 64)
	jurisdiction := swimming.Jurisdiction{
		ID: sql.NullInt64{
			Int64: jurisdictionID,
		},
	}

	ctx["Jurisdiction"] = jurisdiction

	jurisdictions, err := swimming.FindJurisdictionsInUseByStandards(sc.DB)
	if err != nil {
		log.Printf("times.%v", err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	ctx["Jurisdictions"] = jurisdictions

	if jurisdictionID > 0 {
		timeStandards, err := FindTimeStandardsByJurisdiction(jurisdiction, sc.DB)
		if err != nil {
			log.Printf("times.%v", err)
			http.Error(res, err.Error(), http.StatusInternalServerError)
		}
		ctx["TimeStandards"] = timeStandards
	} else {
		timeStandards, err := FindAllTimeStandards(sc.DB)
		if err != nil {
			log.Printf("times.%v", err)
			http.Error(res, err.Error(), http.StatusInternalServerError)
		}
		ctx["TimeStandards"] = timeStandards
	}

	html := utils.GetTemplate("base", "timestandards")
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.TimeStandardsView: %v", err)
	}
}

func (sc *StandardsController) TimeStandardView(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), sc.BaseTemplateData)

	id, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	timeStandard, err := GetTimeStandard(id, sc.DB)
	if err != nil || timeStandard == nil {
		log.Printf("times.%v (%d)", err, id)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}

	age, err := strconv.ParseInt(req.URL.Query().Get("age"), 10, 64)
	if err != nil && timeStandard.MinAgeTime != nil {
		age = *timeStandard.MinAgeTime
	}
	if timeStandard.MinAgeTime != nil && age < *timeStandard.MinAgeTime {
		age = *timeStandard.MinAgeTime
	}
	if timeStandard.MaxAgeTime != nil && age > *timeStandard.MaxAgeTime {
		age = *timeStandard.MaxAgeTime
	}

	gender := req.URL.Query().Get("gender")
	if gender == "" {
		gender = swimming.GenderFemale
	}
	course := req.URL.Query().Get("course")
	if course == "" {
		course = swimming.DefaultCourse
	}

	standardDefinition := StandardDefinition{
		Age:    sql.NullInt64{Int64: age, Valid: true},
		Gender: gender,
		Course: course,
	}

	example := StandardTime{
		TimeStandard: *timeStandard,
		Definition:   standardDefinition,
	}
	standardTimes, err := findStandardTimes(example, sc.DB)
	if err != nil {
		log.Printf("times.%v", err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	ctx["Age"] = age
	ctx["Gender"] = gender
	ctx["Course"] = course
	ctx["TimeStandard"] = timeStandard
	ctx["StandardTimes"] = standardTimes

	minAge := timeStandard.MinAgeTime
	maxAge := timeStandard.MaxAgeTime
	var ages []int64
	if minAge != nil && maxAge != nil {
		for i := *minAge; i <= *maxAge && *maxAge > 0; i++ {
			ages = append(ages, i)
		}
	}

	ctx["Ages"] = ages

	meets, err := FindMeetsByTimeStandard(*timeStandard, sc.DB)
	if err != nil {
		log.Printf("TimeStandardView.%v", err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	ctx["Meets"] = meets

	html := utils.GetTemplateWithFunctions("base", "timestandard", template.FuncMap{
		"Title":              utils.Title,
		"FormatMilliseconds": utils.FormatMilliseconds,
	})
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.TimeStandardView: %v", err)
	}
}

func (sc *RecordsController) RecordsListView(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), sc.BaseTemplateData)

	recordSets, err := FindRecordSets(sc.DB)
	if err != nil {
		log.Printf("times.%v", err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	ctx["RecordSets"] = recordSets

	html := utils.GetTemplate("base", "records-list")
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.RecordsListView: %v", err)
	}
}

func (rc *RecordsController) RecordsView(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), rc.BaseTemplateData)

	recordSetId, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	recordSet, err := FindRecordSet(recordSetId, rc.DB)
	if err != nil || recordSet == nil {
		log.Printf("times.%v (%d)", err, recordSetId)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}

	err = LoadRecordsBrowser(ctx, recordSet, req.URL.Query(), rc.DB)
	if err != nil {
		log.Printf("times.%v", err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	recentRecords, err := findRecentRecords(*recordSet, rc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}
	topRecordHolders, err := findTopRecordHolders(*recordSet, rc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	ctx["RecentRecords"] = recentRecords
	ctx["TopRecordHolders"] = topRecordHolders

	html := utils.GetTemplateWithFunctions("base", "records", template.FuncMap{
		"Title":              utils.Title,
		"Lowercase":          utils.Lowercase,
		"FormatMilliseconds": utils.FormatMilliseconds,
	})
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.RecordsView: %v", err)
	}
}

// LoadRecordsBrowser adds to the context the records of a record set, filtered by the age, gender and course
// query parameters, together with the values needed to render the filter.
func LoadRecordsBrowser(ctx map[string]any, recordSet *RecordSet, query url.Values, db storage.Database) error {
	ageRanges, err := findRecordsAgeRanges(*recordSet, db)
	if err != nil {
		log.Printf("times.%v", err)
	}

	ageParam := query.Get("age")
	age := int64(0)

	// Deal with age groups
	if ageParam != "All" {
		// Checks whether the age is a single number
		age, err = strconv.ParseInt(ageParam, 10, 64)
		if err != nil && len(ageParam) > 0 {
			// In case the age is not a single number
			minMaxAge := strings.Split(ageParam, "-")
			minAge, err := strconv.ParseInt(minMaxAge[0], 10, 64)
			if err == nil {
				age = minAge
			} else if len(minMaxAge) > 1 {
				maxAge, err := strconv.ParseInt(minMaxAge[1], 10, 64)
				if err == nil {
					age = maxAge
				}
			}
		} else if len(ageParam) == 0 && len(ageRanges) > 0 {
			// In case the age is not informed, use the first age range
			if ageRanges[0].MinAge != nil {
				age = *ageRanges[0].MinAge
			} else if ageRanges[0].MaxAge != nil {
				age = *ageRanges[0].MaxAge
			}
		}
	}

	gender := query.Get("gender")
	if gender == "" {
		gender = swimming.GenderFemale
	}
	course := query.Get("course")
	if course == "" {
		course = swimming.DefaultCourse
	}

	definition := RecordDefinition{
		Age:    age,
		Gender: gender,
		Course: course,
	}
	records, err := FindRecordsByRecordSet(*recordSet, definition, db)
	if err != nil {
		return fmt.Errorf("LoadRecordsBrowser.%v", err)
	}

	ctx["AgeRange"] = ageParam
	ctx["AgeRanges"] = ageRanges
	ctx["Age"] = age
	ctx["Gender"] = gender
	ctx["Course"] = course
	ctx["RecordSet"] = recordSet
	ctx["RecordDefinition"] = definition
	ctx["Records"] = groupRecordsByDefinition(records)

	return nil
}

func (rc *RecordsController) RecordHistoryView(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), rc.BaseTemplateData)

	id, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	recordSet := RecordSet{
		ID: id,
	}

	defId, _ := strconv.ParseInt(req.URL.Query().Get(":defId"), 10, 64)
	recordDefinition, err := getRecordDefinition(defId, rc.DB)
	if err != nil || recordDefinition == nil {
		log.Printf("times.RecordHistoryView (%d): %v", defId, err)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}

	ctx["RecordDefinition"] = recordDefinition

	records, err := findRecordsByDefinition(*recordDefinition, recordSet, rc.DB)
	if err != nil {
		log.Printf("times.RecordHistoryView (%d): %v", defId, err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	ctx["Records"] = records

	if len(records) > 0 {
		ctx["RecordSet"] = records[0].RecordSet

		jurisdiction := records[0].RecordSet.Jurisdiction
		jurisdiction.Title = jurisdiction.GetTitle()
		jurisdiction.SubTitle = jurisdiction.GetSubTitle()
		ctx["Jurisdiction"] = jurisdiction
	}

	html := utils.GetTemplateWithFunctions("base", "record-history", template.FuncMap{
		"Title":              utils.Title,
		"FormatMilliseconds": utils.FormatMilliseconds,
	})
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.RecordHistoryView: %v", err)
	}
}

func (rc *RecordsController) RecordSwimmerView(res http.ResponseWriter, req *http.Request) {
	sessionData := storage.NewSessionData(req)
	ctx := map[string]any{
		"BaseTemplateData": rc.BaseTemplateData,
		"SessionData":      sessionData,
	}

	id, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	recordSet, err := FindRecordSet(id, rc.DB)
	if err != nil || recordSet == nil {
		log.Printf("times.RecordSwimmerView (%d): %v", id, err)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}
	ctx["RecordSet"] = recordSet

	swimmerId, _ := strconv.ParseInt(req.URL.Query().Get(":swimmerId"), 10, 64)
	swimmer, err := swimming.FindSwimmer(swimmerId, rc.DB)
	if err != nil || swimmer == nil {
		log.Printf("times.RecordSwimmerView (%d): %v", swimmerId, err)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}
	ctx["Swimmer"] = swimmer

	active := req.URL.Query().Get("active")
	ctx["Active"] = active

	records, err := findRecordsBySwimmer(recordSet, swimmer, active == "true", rc.DB)
	if err != nil {
		log.Printf("times.RecordSwimmerView (%d): %v", swimmerId, err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}
	ctx["Records"] = records

	html := utils.GetTemplateWithFunctions("base", "record-holder", template.FuncMap{
		"Title":              utils.Title,
		"FormatMilliseconds": utils.FormatMilliseconds,
	})
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.RecordSwimmerView: %v", err)
	}
}

func (rc *RecordsController) RecordPosterView(res http.ResponseWriter, req *http.Request) {
	id, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	recordSet := RecordSet{
		ID: id,
	}
	records, err := findRecordsPoster(recordSet, rc.DB)
	if err != nil {
		log.Printf("times.RecordPosterView: %v", err)
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
	records = groupPosterRecordsByDefinition(records)

	for _, record := range records {
		if record.Field == "TIME" {
			value, err := strconv.ParseInt(record.Value, 10, 64)
			if err != nil {
				log.Printf("Error parsing record.Value to int64: %v", err)
				continue
			}
			record.Value = utils.FormatMilliseconds(value)
		}
	}

	ctx := map[string]any{
		"Records":    records,
		"LastUpdate": time.Now(),
	}

	report := utils.GetSvgReportTemplate("records-team-poster")
	res.Header().Set("Content-Type", "image/svg+xml")

	err = report.Execute(res, ctx)
	if err != nil {
		log.Printf("times.RecordPosterView: %v", err)
	}
}

func (rc *RecordsController) RecordPageView(res http.ResponseWriter, req *http.Request, _ *storage.SessionData) {
	id, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	recordSet := RecordSet{
		ID: id,
	}

	recentRecords, err := findRecentRecords(recordSet, rc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	topRecordHolders, err := findTopRecordHolders(recordSet, rc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	recordsAgeRanges, err := findRecordsAgeRanges(recordSet, rc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	showHistory := req.URL.Query().Get("history") == "true"

	var recordsHistory map[int64][]*Record
	if showHistory {
		recordsHistory, err = findRecordsHistoryByRecordSet(recordSet, rc.DB)
		if err != nil {
			log.Printf("times.%v", err)
		}
	}

	recordsGenderCourse := make(map[string][]*Record)
	for _, ranges := range recordsAgeRanges {
		definition := RecordDefinition{
			Gender: "FEMALE",
			Course: "SHORT",
			MinAge: ranges.MinAge,
			MaxAge: ranges.MaxAge,
		}
		recordsGenderCourse[fmt.Sprintf("female-short-%s", ranges.AgeRange())], err = findRecordsByAgeGroup(recordSet, definition, rc.DB)
		if err != nil {
			log.Printf("times.%v", err)
			break
		}

		definition = RecordDefinition{
			Gender: "FEMALE",
			Course: "LONG",
			MinAge: ranges.MinAge,
			MaxAge: ranges.MaxAge,
		}
		recordsGenderCourse[fmt.Sprintf("female-long-%s", ranges.AgeRange())], err = findRecordsByAgeGroup(recordSet, definition, rc.DB)
		if err != nil {
			log.Printf("times.%v", err)
			break
		}

		definition = RecordDefinition{
			Gender: "MALE",
			Course: "SHORT",
			MinAge: ranges.MinAge,
			MaxAge: ranges.MaxAge,
		}
		recordsGenderCourse[fmt.Sprintf("male-short-%s", ranges.AgeRange())], err = findRecordsByAgeGroup(recordSet, definition, rc.DB)
		if err != nil {
			log.Printf("times.%v", err)
			break
		}

		definition = RecordDefinition{
			Gender: "MALE",
			Course: "LONG",
			MinAge: ranges.MinAge,
			MaxAge: ranges.MaxAge,
		}
		recordsGenderCourse[fmt.Sprintf("male-long-%s", ranges.AgeRange())], err = findRecordsByAgeGroup(recordSet, definition, rc.DB)
		if err != nil {
			log.Printf("times.%v", err)
			break
		}
	}

	if showHistory {
		for _, records := range recordsGenderCourse {
			attachRecordsHistory(records, recordsHistory)
		}
	}

	ctx := map[string]any{
		"RecordSet":           recordSet,
		"RecentRecords":       recentRecords,
		"TopRecordHolders":    topRecordHolders,
		"RecordsAgeRanges":    recordsAgeRanges,
		"RecordsGenderCourse": recordsGenderCourse,
	}

	report := utils.GetHtmlReportTemplate("records-team-page")
	res.Header().Set("Content-Type", "text/html")

	err = report.Execute(res, ctx)
	if err != nil {
		log.Printf("times.RecordPageView: %v", err)
	}
}

func (sc *StandardsController) StandardsEventView(res http.ResponseWriter, req *http.Request) {
	ctx := modules.InitializeRequestContext(storage.NewSessionData(req), sc.BaseTemplateData)

	id, _ := strconv.ParseInt(req.URL.Query().Get(":id"), 10, 64)
	timeStandard, err := GetTimeStandard(id, sc.DB)
	if err != nil || timeStandard == nil {
		log.Printf("times.%v (%d)", err, id)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}
	ctx["TimeStandard"] = timeStandard

	definitionId, _ := strconv.ParseInt(req.URL.Query().Get(":eventId"), 10, 64)
	standardDefinition, err := GetStandardDefinition(definitionId, sc.DB)
	if err != nil || standardDefinition == nil {
		log.Printf("times.%v (%d)", err, definitionId)
		utils.ErrorHandler(res, req, ctx, http.StatusNotFound)
		return
	}

	ctx["Distance"] = standardDefinition.Distance
	ctx["Style"] = standardDefinition.Style
	ctx["Event"] = fmt.Sprintf("%d-%s", standardDefinition.Distance, standardDefinition.Style)

	minimum, maximum, err := FindMinAndMaxStandardAges(timeStandard, sc.DB)
	if err != nil {
		log.Printf("times.%v", err)
	}

	ctx["Age"] = standardDefinition.Age

	var ages []int64
	for i := minimum; i <= maximum; i++ {
		ages = append(ages, i)
	}
	ctx["Ages"] = ages

	ctx["Gender"] = standardDefinition.Gender
	ctx["Course"] = standardDefinition.Course

	standardTimes, err := findStandardsEvent(timeStandard, standardDefinition, sc.DB)
	standardTimes = calculateDifferences(standardTimes)
	if err != nil {
		log.Printf("times.%v (%d-%s)", err, standardDefinition.Distance, utils.Title(standardDefinition.Style))
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	ctx["StandardTimes"] = standardTimes
	reversedStandardTimes := slices.Clone(standardTimes)
	slices.Reverse(reversedStandardTimes)
	ctx["InvertedStandardTimes"] = reversedStandardTimes

	html := utils.GetTemplateWithFunctions("base", "standards-event", template.FuncMap{
		"Title":              utils.Title,
		"Lowercase":          utils.Lowercase,
		"FormatMilliseconds": utils.FormatMilliseconds,
	})
	err = html.Execute(res, ctx)
	if err != nil {
		log.Printf("times.StandardsEventView: %v", err)
	}
}
