package poke_api

const (
	baseURL 		= "https://pokeapi.co/api/v2/"
	locationListURL = "location-area/"
	pokemonURL		= "pokemon/"
)
type LocationResult struct {
    Name 			string	`json:"name"`
    URL  			string	`json:"url"`
}
type locationAreasList struct {
	Count    		int     `json:"count"`
	Next     		*string `json:"next"`
	Previous 		*string `json:"previous"`
	Results  		[]LocationResult `json:"results"`
}
type locationInfo struct {
	ID        		int		`json:"id"`
	Location  		struct {
		Name 		string	`json:"name"`
		URL  		string  `json:"url"`
	} 				        `json:"location"`
	Name			string  `json:"name"`
	PokemonList 	[]struct {
		Pokemon 	struct {
			Name 	string	`json:"name"`
			URL  	string	`json:"url"`
		} 				  	`json:"pokemon"`
	} 					  	`json:"pokemon_encounters"`
}
type PokemonInfo struct {
	Abilities 		[]struct {
		Ability 	struct {
			Name 	string 	`json:"name"`
			URL  	string 	`json:"url"`
		} 				   	`json:"ability"`
		IsHidden 	bool 	`json:"is_hidden"`
		Slot     	int  	`json:"slot"`
	} 						`json:"abilities"`
	BaseExperience 	int 	`json:"base_experience"`
	Height          int     `json:"height"`
	Name          	string 	`json:"name"`
	Stats []struct {
		BaseStat 	int 	`json:"base_stat"`
		Effort   	int 	`json:"effort"`
		Stat     	struct {
			Name 	string 	`json:"name"`
			URL  	string 	`json:"url"`
		} 					`json:"stat"`
	} 						`json:"stats"`
	Types []struct {
		Slot 		int 	`json:"slot"`
		Type 		struct {
			Name 	string 	`json:"name"`
			URL  	string 	`json:"url"`
		} 					`json:"type"`
	} 						`json:"types"`
	Weight 			int 	`json:"weight"`
}
