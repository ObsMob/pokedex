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
func parseLocationInput(locationsList poke_api.LocationAreasList, input string) (string, error) {
    
	for _, loc := range locationsList.Results {
        if loc.Name == input {
            return loc.URL, nil
        }
    }

    if index, err := strconv.Atoi(input); err == nil {
		if 1 <= index && index <= len(locationsList.Results) {
			return locationsList.Results[index-1].URL, nil
		}
	}

    return "", fmt.Errorf("Invalid location: %s", input)
}
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	startURL := poke_api.BaseURL + poke_api.LocationListURL
	cfg := config {
		currentURL: &startURL,
		cache: poke_cache.NewCache(10 * time.Second),
	}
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

