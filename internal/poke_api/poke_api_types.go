package poke_api

const BaseURL = "https://pokeapi.co/api/v2/"
const LocationListURL = "location-area/"

type locationAreasList struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string  `json:"name"`
		URL  string  `json:"url"`
	} 				 `json:"results"`
}
