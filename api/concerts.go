package api

import "fmt"

type ArtistLocations struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
}

type ArtistDates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type ArtistRelations struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

func FetchLocations(id int) (ArtistLocations, error) {
	var locations ArtistLocations
	err := fetchJSON(fmt.Sprintf("/locations/%d", id), &locations)
	return locations, err
}

func FetchDates(id int) (ArtistDates, error) {
	var dates ArtistDates
	err := fetchJSON(fmt.Sprintf("/dates/%d", id), &dates)
	return dates, err
}

func FetchRelations(id int) (ArtistRelations, error) {
	var relations ArtistRelations
	err := fetchJSON(fmt.Sprintf("/relation/%d", id), &relations)
	return relations, err
}
