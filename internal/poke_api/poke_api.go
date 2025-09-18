package poke_api

import (
	"fmt"
	"net/http"
	"encoding/json"
	"io"
	"github.com/ObsMob/pokedex/internal/poke_cache"
)

func GetLocationAreas(pageURL *string, c *poke_cache.Cache) (locationAreasList, error) {
	var url string
	if pageURL != nil {
		url = *pageURL
	} else {
		return locationAreasList{}, fmt.Errorf("passed URL invalid: %v", *pageURL)
	}
	
	var data locationAreasList
	if bytes, ok := c.Get(url); ok {
    	if err := json.Unmarshal(bytes, &data); err != nil {
        	return locationAreasList{}, fmt.Errorf("Cache Decode failed: %w", err)
    	}
		fmt.Println("---Cache successful---")
		fmt.Println()
    	return data, nil
	}

	res, err := http.Get(url)
    if err != nil {
        return locationAreasList{}, fmt.Errorf("GET failed: %w", err)
    }
    defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return locationAreasList{}, fmt.Errorf("Read failed: %w", err)
	}
	
    if err := json.Unmarshal(bytes, &data); err != nil {
        return locationAreasList{}, fmt.Errorf("Decode failed: %w", err)
    }

	c.Add(url, bytes)
    return data, nil
}
