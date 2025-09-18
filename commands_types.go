package main

import "github.com/ObsMob/pokedex/internal/poke_cache"

type cliCommand struct {
	name		string
	description	string
	callback	func(*config) error
}
type config struct{
	nextURL		*string
	previousURL	*string
	cache		*poke_cache.Cache
}
