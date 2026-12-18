package api

import (
	"errors"
	"fmt"
)

var ErrArtistNotFound = errors.New("artist not found")

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

func FetchArtists() ([]Artist, error) {
	var artists []Artist
	err := fetchJSON("/artists", &artists)
	return artists, err
}

func FetchArtistByID(id int) (Artist, error) {
	if id <= 0 {
		return Artist{}, fmt.Errorf("invalid artist ID: %d", id)
	}

	var artist Artist
	err := fetchJSON(fmt.Sprintf("/artists/%d", id), &artist)
	if err == errNotFound {
		return Artist{}, ErrArtistNotFound
	}
	if err != nil {
		return Artist{}, err
	}
	// The API can return HTTP 200 with an empty artist for an unknown ID.
	if artist.ID != id {
		return Artist{}, ErrArtistNotFound
	}
	return artist, nil
}
