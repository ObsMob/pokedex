package config

import (
	"github.com/ObsMob/pokedex/internal/poke_cache"
)

type PokemonInfo struct {
	// Abilities 	[]struct {
	// 	Ability 	struct {
	// 		Name 	string 	`json:"name"`
	// 		URL  	string 	`json:"url"`
	// 	} 				   	`json:"ability"`
	// 	IsHidden 	bool 	`json:"is_hidden"`
	// 	Slot     	int  	`json:"slot"`
	// } 					`json:"abilities"`
	Name          	string 	`json:"name"`
	BaseExperience 	int 	`json:"base_experience"`
	Height          int     `json:"height"`
	Weight 			int 	`json:"weight"`
	Stats 			[]struct {
		BaseStat 	int 	`json:"base_stat"`
		Stat     	struct {
			Name 	string 	`json:"name"`
		} 					`json:"stat"`
	} 						`json:"stats"`
	Types 			[]struct {
		Type 		struct {
			Name 	string 	`json:"name"`
		} 					`json:"type"`
	} 						`json:"types"`

}

type Config struct {
	Cache			*poke_cache.Cache
	CurrentURL  	*string
	NextURL			*string
	PreviousURL		*string
	LastCommand 	string
	Pokedex			map[string]PokemonInfo
}