package handlers

import (
	"net/http"

	"groupie-tracker/api"
	"groupie-tracker/utils"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if !validRequest(w, r, "/") {
		return
	}

	artists, err := api.FetchArtists()
	if err != nil {
		utils.RenderError(w, http.StatusInternalServerError, "Could not load artists.")
		return
	}
	utils.RenderPage(w, "templates/index.html", artists)
}
