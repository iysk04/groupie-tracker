package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "https://groupietrackers.01edu.ai/api"

var client = &http.Client{Timeout: 10 * time.Second}
var errNotFound = errors.New("API resource not found")

func fetchJSON(path string, result any) error {
	response, err := client.Get(baseURL + path)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned HTTP %d", path, response.StatusCode)
	}

	return json.NewDecoder(response.Body).Decode(result)
}
