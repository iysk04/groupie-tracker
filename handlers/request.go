package handlers

import (
	"net/http"

	"groupie-tracker/utils"
)

func validRequest(w http.ResponseWriter, r *http.Request, path string) bool {
	if r.URL.Path != path {
		utils.RenderError(w, http.StatusNotFound, "Page not found.")
		return false
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		utils.RenderError(w, http.StatusMethodNotAllowed, "Method not allowed.")
		return false
	}
	return true
}
