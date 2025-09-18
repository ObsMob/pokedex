package poke_api

import (
	"fmt"
	"net/http"
	"encoding/json"
	"io"
	"github.com/ObsMob/pokedex/internal/poke_cache"
)

func GetLocationInfo(pageURL string, c *poke_cache.Cache) (locationInfo, error) {
	var data locationInfo
	if bytes, ok := c.Get(pageURL); ok {
		if err := json.Unmarshal(bytes, &data); err != nil {
			return locationInfo{}, fmt.Errorf("Cache Decode failed: %w", err)
		}
		return data, nil
	}

	res, err := http.Get(pageURL)
	if err != nil {
		return locationInfo{}, fmt.Errorf("GET failed: %w", err)
	}
	defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return locationInfo{}, fmt.Errorf("Read failed: %w", err)
	}

	if err := json.Unmarshal(bytes, &data); err != nil {
		return locationInfo{}, fmt.Errorf("Decode failed: %w", err)
	}

	c.Add(pageURL, bytes)
	return data, nil
}
func GetLocationAreas(pageURL *string, c *poke_cache.Cache) (LocationAreasList, error) {
	var url string
	if pageURL == nil {
		return LocationAreasList{}, fmt.Errorf("passed URL invalid: %v", pageURL)
	}
	url = *pageURL
	
	var data LocationAreasList
	if bytes, ok := c.Get(url); ok {
    	if err := json.Unmarshal(bytes, &data); err != nil {
        	return LocationAreasList{}, fmt.Errorf("Cache Decode failed: %w", err)
    	}
    	return data, nil
	}

	res, err := http.Get(url)
    if err != nil {
        return LocationAreasList{}, fmt.Errorf("GET failed: %w", err)
    }
    defer res.Body.Close()

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreasList{}, fmt.Errorf("Read failed: %w", err)
	}
	
    if err := json.Unmarshal(bytes, &data); err != nil {
        return LocationAreasList{}, fmt.Errorf("Decode failed: %w", err)
    }

	c.Add(url, bytes)
    return data, nil
}
