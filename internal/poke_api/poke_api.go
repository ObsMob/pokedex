package poke_api

import (
	"fmt"
	"net/http"
	"encoding/json"
)

func GetLocationAreas(pageURL *string) (locationAreasList, error) {
	var url string
	if pageURL != nil {
		url = *pageURL
	} else {
		return locationAreasList{}, fmt.Errorf("URL passed invalid: %v", *pageURL)
	}
	
	res, err := http.Get(url)
    if err != nil {
        return locationAreasList{}, fmt.Errorf("GET failed: %w", err)
    }
    defer res.Body.Close()

    var data locationAreasList
    if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
        return locationAreasList{}, fmt.Errorf("Decode failed: %w", err)
    }
    return data, nil
}
