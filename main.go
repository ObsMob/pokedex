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
func addPokemon(cfg *config.Config, pokemonInfo config.PokemonInfo) error {
	cfg.Pokedex[pokemonInfo.Name] = pokemonInfo
	return nil
}
func newConfig() config.Config {
	return config.Config {
		Cache: poke_cache.NewCache(10 * time.Second),
		Pokedex: make(map[string]config.PokemonInfo),
	}
}
func printPokeInfo(p config.PokemonInfo) {
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Exp: %d\n", p.BaseExperience)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)

	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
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

