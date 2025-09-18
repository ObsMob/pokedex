package main

import "github.com/ObsMob/pokedex/internal/poke_cache"

type cliCommand struct {
	name		string
	description	string
	callback	func(*config, ...string) error
}
type config struct{
	nextURL			*string
	currentURL  	*string
	previousURL		*string
	lastCommand 	string
	cache			*poke_cache.Cache
}
