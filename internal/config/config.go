package config

import (
	"github.com/ObsMob/pokedex/internal/poke_cache"
)

type Pokemon struct {
	Name			string

}
type Config struct {
	Cache			*poke_cache.Cache
	CurrentURL  	*string
	NextURL			*string
	PreviousURL		*string
	LastCommand 	string
	Pokedex			map[string]Pokemon
}