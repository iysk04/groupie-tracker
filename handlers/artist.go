package handlers

import (
	"net/http"
	"strconv"

	"groupie-tracker/api"
	"groupie-tracker/utils"
)

type artistPageData struct {
	Artist    api.Artist
	Locations api.ArtistLocations
	Dates     api.ArtistDates
	Relation  api.ArtistRelations
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	if !validRequest(w, r, "/artist") {
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		utils.RenderError(w, http.StatusBadRequest, "Invalid artist ID.")
		return
	}

	artist, err := api.FetchArtistByID(id)
	if err == api.ErrArtistNotFound {
		utils.RenderError(w, http.StatusNotFound, "Artist not found.")
		return
	}
	if err != nil {
		utils.RenderError(w, http.StatusInternalServerError, "Could not load artist details.")
		return
	}

	locations, err := api.FetchLocations(id)
	if err != nil || locations.ID != id {
		utils.RenderError(w, http.StatusInternalServerError, "Could not load concert locations.")
		return
	}

	dates, err := api.FetchDates(id)
	if err != nil || dates.ID != id {
		utils.RenderError(w, http.StatusInternalServerError, "Could not load concert dates.")
		return
	}

	relation, err := api.FetchRelations(id)
	if err != nil || relation.ID != id {
		utils.RenderError(w, http.StatusInternalServerError, "Could not load the concert schedule.")
		return
	}

	data := artistPageData{
		Artist:    artist,
		Locations: locations,
		Dates:     dates,
		Relation:  relation,
	}
	utils.RenderPage(w, "templates/artist.html", data)
}
