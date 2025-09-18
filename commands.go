package main

import (
	"fmt"
	"os"
	"github.com/ObsMob/pokedex/internal/poke_api"
	"sort"
)

func commandExit(cfg *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	fmt.Println()
	os.Exit(0)
	return nil
}
func commandHelp(cfg *config, args ...string) error {
	cfg.lastCommand = "help"

	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	commands := getCommands()
	var commandKeys []string

	for key := range commands {
		commandKeys = append(commandKeys, key)
	}
	sort.Strings(commandKeys)
	
	for _, key := range commandKeys {
		command := commands[key]
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
func commandMapf(cfg *config, args ...string) error {
	var pageURL *string

	if cfg.lastCommand == "map" || cfg.lastCommand == "mapb" {
		if cfg.nextURL == nil {
			return fmt.Errorf("you're on the last page")
		}
		pageURL = cfg.nextURL
		cfg.currentURL = cfg.nextURL
	} else {
		pageURL = cfg.currentURL
	}

	locationList, err := poke_api.GetLocationAreas(pageURL, cfg.cache)
	if err != nil {
		return err
	}

	cfg.nextURL = locationList.Next
	cfg.previousURL = locationList.Previous
	cfg.lastCommand = "map"

	for i, result := range locationList.Results {
        fmt.Printf("%d. %s\n", i+1, result.Name)
    }
    return nil
}
func commandMapb(cfg *config, args ...string) error {
	var pageURL *string

	if cfg.lastCommand == "map" || cfg.lastCommand == "mapb" {
		if cfg.previousURL == nil {
			return fmt.Errorf("you're on the first page")
		}
		pageURL = cfg.previousURL
		cfg.currentURL = cfg.previousURL
	} else {
		pageURL = cfg.currentURL
	}

	locationList, err := poke_api.GetLocationAreas(pageURL, cfg.cache)
	if err != nil {
		return err
	}

	cfg.nextURL = locationList.Next
	cfg.previousURL = locationList.Previous
	cfg.lastCommand = "mapb"

	for i, result := range locationList.Results {
        fmt.Printf("%d. %s\n", i+1, result.Name)
    }
    return nil
}
func commandExplore(cfg *config, args ...string) error {
	cfg.lastCommand = "explore"

	if cfg.currentURL == nil {
		cfg.currentURL = cfg.nextURL
	}

	locationList, err := poke_api.GetLocationAreas(cfg.currentURL, cfg.cache)
	if err != nil {
		return err
	}

	var area string
	for _, arg := range args {
		area = area + arg
	}

	url, err := parseLocationInput(locationList, area)
	if err != nil {
		return err
	}

	locationInfo, err := poke_api.GetLocationInfo(url, cfg.cache)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locationInfo.Name)
	fmt.Println()
	fmt.Println("Found Pokemon:")
	for _, entry := range locationInfo.PokemonList {
		fmt.Printf(" - %s\n", entry.Pokemon.Name)
	}
	return nil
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
		description: "Lists Pokemon in specified Area",
		callback:	 commandExplore,
	},
	}
}
