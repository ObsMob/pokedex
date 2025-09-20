package main

import (
	"fmt"
	"os"
	"sort"
	"math/rand"
	"strings"

	"github.com/ObsMob/pokedex/internal/poke_api"
	"github.com/ObsMob/pokedex/internal/config"	
)

func commandExit(cfg *config.Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	fmt.Println()
	os.Exit(0)
	return nil
}
func commandHelp(cfg *config.Config, args ...string) error {
	cfg.LastCommand = "help"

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
func commandMapf(cfg *config.Config, args ...string) error {
	var pageURL *string

	if cfg.LastCommand == "map" || cfg.LastCommand == "mapb" {
		if cfg.NextURL == nil {
			return fmt.Errorf("you're on the last page")
		}
		pageURL = cfg.NextURL
		cfg.CurrentURL = cfg.NextURL
	} else {
		pageURL = cfg.CurrentURL
	}

	locationList, err := poke_api.GetLocationAreas(pageURL, cfg)
	if err != nil {
		return err
	}

	cfg.NextURL = locationList.Next
	cfg.PreviousURL = locationList.Previous
	cfg.LastCommand = "map"

	for i, result := range locationList.Results {
        fmt.Printf("%d. %s\n", i+1, result.Name)
    }
    return nil
}
func commandMapb(cfg *config.Config, args ...string) error {
	var pageURL *string

	if cfg.LastCommand == "map" || cfg.LastCommand == "mapb" {
		if cfg.PreviousURL == nil {
			return fmt.Errorf("you're on the first page")
		}
		pageURL = cfg.PreviousURL
		cfg.CurrentURL = cfg.PreviousURL
	} else {
		pageURL = cfg.CurrentURL
	}

	locationList, err := poke_api.GetLocationAreas(pageURL, cfg)
	if err != nil {
		return err
	}

	cfg.NextURL = locationList.Next
	cfg.PreviousURL = locationList.Previous
	cfg.LastCommand = "mapb"

	for i, result := range locationList.Results {
        fmt.Printf("%d. %s\n", i+1, result.Name)
    }
    return nil
}
func commandExplore(cfg *config.Config, args ...string) error {
	cfg.LastCommand = "explore"

	locationList, err := poke_api.GetLocationAreas(cfg.CurrentURL, cfg)
	if err != nil {
		return err
	}

	var area string
	for _, arg := range args {
		area = area + arg
	}

	url, err := parseLocationInput(locationList.Results, area)
	if err != nil {
		return err
	}

	locationInfo, err := poke_api.GetLocationInfo(url, cfg)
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
func commandCatch(cfg *config.Config, args ...string) error {
	cfg.LastCommand = "catch"

	var pokeName string
	for _, arg := range args {
		pokeName = pokeName + arg
	}
	if len(args) > 1 {
		return fmt.Errorf("Invalid Pokemon: %s", pokeName)
	}

	if _, ok := cfg.Pokedex[pokeName]; ok {
		fmt.Printf("%s already caught!", pokeName)
		fmt.Println()
		return nil
	}

	pokemonInfo, err := poke_api.GetPokemonInfo(pokeName, cfg)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonInfo.Name)
	fmt.Println(strings.Repeat("-", 26+len(pokemonInfo.Name)))
	miss := missRateCalc(pokemonInfo.BaseExperience)

	if rand.Float64() > miss {
		fmt.Printf("%s was caught!\n", pokemonInfo.Name)
		fmt.Println()
		
		err := addPokemon(cfg, pokemonInfo)
		if err != nil {
			return err
		}
		return nil

	} else {
		fmt.Printf("%s has escaped!", pokemonInfo.Name)
		fmt.Println()

		return nil
	}
}
func commandInspect(cfg *config.Config, args ...string) error {
	cfg.LastCommand = "inspect"

	var pokeName string
	for _, arg := range args {
		pokeName = pokeName + arg
	}
	if len(args) > 1 {
		return fmt.Errorf("Invalid Pokemon: %s", pokeName)
	}

	if _, err := poke_api.GetPokemonInfo(pokeName, cfg); err != nil  {
		return err
	}

	pokemon, ok := cfg.Pokedex[pokeName]
	if !ok {
		return fmt.Errorf("%s has not been caught yet!", pokeName)
	}

	printPokeInfo(pokemon)
	return nil

}
func commandPokedex(cfg *config.Config, args ...string) error {
	cfg.LastCommand = "pokedex"

	fmt.Println("Caught Pokemon:")
	fmt.Println()
	if len(cfg.Pokedex) == 0 {
		fmt.Println("-----None!-----")
	} else {
		for pokeName, _ := range cfg.Pokedex {
			fmt.Printf("  - %s\n", pokeName)
		}
	}
	return nil
}
