package config

import "github.com/ObsMob/pokedex/internal/poke_cache"

type Config struct {
	NextURL			*string
	CurrentURL  	*string
	PreviousURL		*string
	LastCommand 	string
	Cache			*poke_cache.Cache
}