package utils

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

func RenderPage(w http.ResponseWriter, filename string, data any) {
	if err := render(w, filename, data, http.StatusOK); err != nil {
		log.Println("Could not render page:", err)
		RenderError(w, http.StatusInternalServerError, "Could not display the page.")
	}
}

func RenderError(w http.ResponseWriter, status int, message string) {
	data := map[string]any{"StatusCode": status, "Message": message}
	if err := render(w, "templates/error.html", data, status); err != nil {
		log.Println("Could not render error page:", err)
		http.Error(w, message, status)
	}
}

func render(w http.ResponseWriter, filename string, data any, status int) error {
	tmpl, err := template.ParseFiles(filename)
	if err != nil {
		return err
	}

	// Finish the HTML before sending the status so a failed template can still return 500.
	var page bytes.Buffer
	if err := tmpl.Execute(&page, data); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := w.Write(page.Bytes()); err != nil {
		log.Println("Could not send response:", err)
	}
	return nil
}
