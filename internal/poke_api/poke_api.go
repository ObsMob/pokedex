package poke_api

import (
	"fmt"
	"net/http"
	"encoding/json"
	"io"

	"github.com/ObsMob/pokedex/internal/config"
)

func GetLocationInfo(pageURL string, cfg *config.Config) (locationInfo, error) {
	var data locationInfo

	if bytes, ok := cfg.Cache.Get(pageURL); ok {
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

	cfg.Cache.Add(pageURL, bytes)
	return data, nil
}
func GetLocationAreas(pageURL *string, cfg *config.Config) (locationAreasList, error) {
	var url string

	if pageURL == nil {
		startURL := baseURL + locationListURL
		cfg.CurrentURL = &startURL
		url = startURL
	} else {
	url = *pageURL
	}

	var data locationAreasList
	if bytes, ok := cfg.Cache.Get(url); ok {
    	if err := json.Unmarshal(bytes, &data); err != nil {
        	return locationAreasList{}, fmt.Errorf("Cache Decode failed: %w", err)
    	}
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

	cfg.Cache.Add(url, bytes)
    return data, nil
}
func GetPokemonInfo(pokeName string, cfg *config.Config) (config.PokemonInfo, error) {
	pageURL := baseURL + pokemonURL + pokeName
	var data config.PokemonInfo

	if bytes, ok := cfg.Cache.Get(pageURL); ok {
		if err := json.Unmarshal(bytes, &data); err != nil {
			return config.PokemonInfo{}, fmt.Errorf("Cache Decode failed: %w", err)
		}
		return data, nil
	}

	res, err := http.Get(pageURL)
	if err != nil {
		return config.PokemonInfo{}, fmt.Errorf("GET failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return config.PokemonInfo{}, fmt.Errorf("Invalid Pokemon: %s", pokeName)
	}

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return config.PokemonInfo{}, fmt.Errorf("Read failed: %w", err)
	}

	if err := json.Unmarshal(bytes, &data); err != nil {
		return config.PokemonInfo{}, fmt.Errorf("Decode failed: %w", err)
	}

	cfg.Cache.Add(pageURL, bytes)
	return data, nil
}