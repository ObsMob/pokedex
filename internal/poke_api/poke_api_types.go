package poke_api

const (
	BaseURL 		= "https://pokeapi.co/api/v2/"
	LocationListURL = "location-area/"
)

type LocationAreasList struct {
	Count    	int     `json:"count"`
	Next     	*string `json:"next"`
	Previous 	*string `json:"previous"`
	Results  	[]struct {
		Name 	string  `json:"name"`
		URL  	string  `json:"url"`
	} 				 	`json:"results"`
}
type locationInfo struct {
	ID        	int     `json:"id"`
	Location  	struct {
		Name 	string  `json:"name"`
		URL  	string  `json:"url"`
	} 				    `json:"location"`
	Name		string  `json:"name"`
	PokemonList []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} 				`json:"pokemon"`
	} 					`json:"pokemon_encounters"`
}