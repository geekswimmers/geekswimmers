package admin

import (
	"encoding/json"
	"geekswimmers/modules/swimming"
	"geekswimmers/storage"
	"log"
	"net/http"
	"strings"
)

const (
	minSwimmerSearchLength = 2
	maxSwimmerSearchResult = 10
)

// definitionOption is an event and age group that can receive its first record.
type definitionOption struct {
	ID       int64  `json:"id"`
	Event    string `json:"event"`
	AgeRange string `json:"ageRange"`
	AgeValue string `json:"ageValue"`
}

type swimmerOption struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	BirthYear int    `json:"birthYear,omitempty"`
	Team      string `json:"team,omitempty"`
}

// SwimmersResource returns the swimmers matching the name and gender query parameters.
func (ac *AdminController) SwimmersResource(res http.ResponseWriter, req *http.Request, _ *storage.SessionData) {
	name := strings.Join(strings.Fields(req.URL.Query().Get("name")), " ")
	options := []swimmerOption{}

	if len([]rune(name)) >= minSwimmerSearchLength {
		swimmers, err := swimming.SearchSwimmersByName(name, req.URL.Query().Get("gender"), maxSwimmerSearchResult, ac.DB)
		if err != nil {
			log.Printf("admin.SwimmersResource: %v", err)
			http.Error(res, "Error searching swimmers", http.StatusInternalServerError)
			return
		}

		for _, swimmer := range swimmers {
			option := swimmerOption{
				ID:   swimmer.ID,
				Name: strings.TrimSpace(swimmer.FirstName + " " + swimmer.LastName),
				Team: swimmer.Team.Acronym,
			}
			if swimmer.BirthDate.Valid {
				option.BirthYear = swimmer.BirthDate.Time.Year()
			}
			options = append(options, option)
		}
	}

	res.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(res).Encode(options); err != nil {
		log.Printf("admin.SwimmersResource: %v", err)
	}
}
