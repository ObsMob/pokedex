package main

import "github.com/ObsMob/pokedex/internal/config"

type cliCommand struct {
	name			string
	description		string
	callback		func(*config.Config, ...string) error
}
func getCommands() map[string]cliCommand {
	return map[string]cliCommand {
	"exit": {
		name: 		 "exit",
		description: "Exit the Pokedex",
		callback: 	 commandExit,
	},
	"help": {
		name:		 "help",
		description: "Displays a help message",
		callback:	 commandHelp,

	},
	"map": {
		name:		 "map",
		description: "Displays current or next 20 locations",
		callback:	 commandMapf,
	},
	"mapb": {
		name:		 "mapb",
		description: "Displays current or previous 20 locations",
		callback:	 commandMapb,
	},
	"explore": {
		name:		 "explore",
		description: "Lists Pokemon in specified area",
		callback:	 commandExplore,
	},
	"catch": {
		name:		 "catch",
		description: "Attempt to catch a Pokemon",
		callback:	 commandCatch,
	},
	"inspect": {
		name:		 "inspect",
		description: "Displays Pokemon info if caught",
		callback:	 commandInspect,
	},
	"pokedex": {
		name:		 "pokedex",
		description: "Displays names of caught Pokemon",
		callback:	 commandPokedex,
	},
	}
}
