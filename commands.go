package main

import (
	"fmt"
	"os"
	"github.com/ObsMob/pokedex/internal/poke_api"
)

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}
func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:\n")

	for _, command := range getCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
func commandMapf(cfg *config) error {
	if cfg.nextURL == nil {
		return fmt.Errorf("you're on the last page")
	}

	locationList, err := poke_api.GetLocationAreas(cfg.nextURL)
	if err != nil {
		return err
	}
	cfg.nextURL = locationList.Next
	cfg.previousURL = locationList.Previous

	for _, result := range locationList.Results {
        fmt.Println(result.Name)
    }
    return nil
}
func commandMapb(cfg *config) error {
	if cfg.previousURL == nil {
		return fmt.Errorf("you're on the first page")
	}

	locationList, err := poke_api.GetLocationAreas(cfg.previousURL)
	if err != nil {
		return err
	}
	cfg.nextURL = locationList.Next
	cfg.previousURL = locationList.Previous

	for _, result := range locationList.Results {
        fmt.Println(result.Name)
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
		description: "Displays the next 20 locations",
		callback:	 commandMapf,
	},
	"mapb": {
		name:		 "mapb",
		description: "Displays the previous 20 locations",
		callback:	 commandMapb,
	},

	}
}
