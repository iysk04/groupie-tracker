package main

import (
	"log"
	"net/http"

	"groupie-tracker/handlers"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artist", handlers.ArtistHandler)

	files := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", files))

	log.Println("Groupie Tracker is listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
