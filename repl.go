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
	callback func(*config, ...string) error
}

type config struct {
	next string
	previous string
	cache *pokecache.Cache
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
		"explore" : {
			name: "explore",
			description: "explores the area and lists all pokemon found",
			callback: commandExplore,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleanedText := strings.ToLower(strings.TrimSpace(text))
		wordSlice := strings.Split(cleanedText, " ")
		cmd, ok := commands[wordSlice[0]]
		if !ok {
			fmt.Println("command does not exist")
			continue
		}
		cmd.callback(&urlConfig, wordSlice[1:]...)
	}
}

func commandExit(configPointer *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func listCommands(configPointer *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Display 20 location areas subsequent calls will display next 20")
	fmt.Println("mapb: Display 20 previous location areas subsequent calls will display previous 20")
	fmt.Println("explore: Displays the pokemon found in a specific area")
	return nil
}

func commandMap(configPointer *config, args ...string) error {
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

func commandMapBack(configPointer *config, args ...string) error {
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

func commandExplore(configPointer *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("need a specific location for the explore command")
		return nil
	}
	url := "https://pokeapi.co/api/v2/location-area/" + args[0]
	locationData := api.GetLocationData(url, configPointer.cache)
	printPokemonInLocation(locationData, args[0])
	return nil
}

func printPokemonInLocation(locationData api.LocationData, location string) {
	fmt.Printf("Exploring %s...\n", location)
	fmt.Println("Found Pokemon:")
	for _, item := range locationData.PokemonEncounters {
		fmt.Printf("- %s\n", item.Pokemon.Name)
	}
}