package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/RivellionCS/pokedexcli/internal/api"
	"github.com/RivellionCS/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name string
	description string
	callback func(*config) error
}

type config struct {
	next string
	previous string
	cache *pokecache.Cache
}


func cleanInput(text string) []string {
	filteredText := strings.ToLower(strings.TrimSpace(text)) 
	textSlice := strings.Split(filteredText, " ")
	return textSlice
}

func startRepl(cache *pokecache.Cache) {
	urlConfig := config{
		next: "",
		previous: "",
		cache: cache,
	}
	commands := map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: listCommands,
		},
		"map": {
			name: "map",
			description: "Display 20 location areas subsequent calls will display next 20",
			callback: commandMap,
		},
		"mapb": {
			name: "mapb",
			description: "Display the previous 20 location areas subsequent calls will keep moving back",
			callback: commandMapBack,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleanedText := strings.ToLower(strings.TrimSpace(text))
		word := strings.Split(cleanedText, " ")[0]
		for key, value := range commands {
			if key == word {
				value.callback(&urlConfig)
			}
		}
	}
}

func commandExit(configPointer *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func listCommands(configPointer *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Display 20 location areas subsequent calls will display next 20")
	return nil
}

func commandMap(configPointer *config) error {
	mapUrl := ""
	if configPointer.next == "" {
		mapUrl = "https://pokeapi.co/api/v2/location-area"
	} else {
		mapUrl = configPointer.next
	}
	mapData := api.GetMapData(mapUrl, configPointer.cache)
	configPointer.next = mapData.Next
	configPointer.previous = mapData.Previous
	for _, item := range mapData.Results {
		fmt.Println(item.Name)
	}
	return nil
}

func commandMapBack(configPointer *config) error {
	mapUrl := ""
	if configPointer.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	} else {
		mapUrl = configPointer.previous
	}
	mapData := api.GetMapData(mapUrl, configPointer.cache)
	configPointer.next = mapData.Next
	configPointer.previous = mapData.Previous
	printMapResults(mapData)
	return nil
}

func printMapResults(mapData api.PokeMap) {
	for _, item := range mapData.Results {
		fmt.Println(item.Name)
	}
}