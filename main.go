package main

import (
	"fmt"
	"unicode"
	"strings"
	"bufio"
	"os"
	"time"
	"strconv"

	"github.com/ObsMob/pokedex/internal/poke_api"
	"github.com/ObsMob/pokedex/internal/poke_cache"
	"github.com/ObsMob/pokedex/internal/config"	
)

func cleanInput(input string) []string {
	cleaned_runes := []rune{}
	
	for _, r := range input {
		if unicode.IsLetter(r) ||
		    unicode.IsDigit(r) ||
			unicode.IsSpace(r) ||
			r == '-' {
			cleaned_runes = append(cleaned_runes, r)
		} else {
			cleaned_runes = append(cleaned_runes, ' ')
		}
	}

	lowered := strings.ToLower(string(cleaned_runes))
	trimmed := strings.TrimSpace(lowered)
	split := strings.Fields(trimmed)
	return split
}
func parseLocationInput(locationList []poke_api.LocationResult, input string) (string, error) {
    
	for _, loc := range locationList {
        if loc.Name == input {
            return loc.URL, nil
        }
    }

    if index, err := strconv.Atoi(input); err == nil {
		if 1 <= index && index <= len(locationList) {
			return locationList[index-1].URL, nil
		}
	}

    return "", fmt.Errorf("Invalid location: %s", input)
}
func missRateCalc(baseXP int) float64 {
	// Arbitrary parameters found from regression on desmos.com
	// .10 @ 35xp, .65 @ 339xp, .9 @ 635xp
	x := float64(baseXP)
	a := -0.00000160769
	b := 0.00241049
	c := 0.0176024
	return a*x*x+b*x+c
}
func addPokemon(cfg *config.Config, p poke_api.PokemonInfo) error {
	cfg.Pokedex[p.Name] = config.Pokemon{Name: p.Name}
	return nil
}
func newConfig() config.Config {
	return config.Config {
		Cache: poke_cache.NewCache(10 * time.Second),
		Pokedex: make(map[string]config.Pokemon),
	}
}
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := newConfig()
	fmt.Println()
	
	for {
		fmt.Print("Pokedex > ")
		
		if !scanner.Scan() {
			fmt.Println("Error accepting input")
			break
		}
		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}
		commandName := input[0]
		args := []string{}
		if len(input) >= 2 {
			args = input[1:]
		}

		if command, exists := getCommands()[commandName]; !exists {
			fmt.Println()
			fmt.Printf("Unknown command: %s\n", commandName)
			fmt.Println()
			continue
		} else {
			fmt.Println()
			err := command.callback(&cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
			fmt.Println()
			continue
		}
	}
}

