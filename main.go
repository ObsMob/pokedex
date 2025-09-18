package main

import (
	"fmt"
	"unicode"
	"strings"
	"bufio"
	"os"
	"time"
	"github.com/ObsMob/pokedex/internal/poke_api"
	"github.com/ObsMob/pokedex/internal/poke_cache"
)

func cleanInput(input string) []string {
	cleaned_runes := []rune{}
	
	for _, r := range input {
		if unicode.IsLetter(r) ||
			unicode.IsDigit(r) ||
			unicode.IsSpace(r) {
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
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	startURL := poke_api.BaseURL + poke_api.LocationListURL
	cfg := config {
		nextURL: &startURL,
		cache: poke_cache.NewCache(10 * time.Second),
	}
	
	for {
		fmt.Println()
		fmt.Print("Pokedex > ")
		
		if !scanner.Scan() {
			fmt.Println("Error accepting input")
			break
		}
		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		if command, exists := getCommands()[input[0]]; !exists {
			fmt.Printf("Unknown command: %s\n", input[0])
			continue
		} else {
			err := command.callback(&cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		}
	}
	
}
