package main

import (
	"bufio"
	"fmt"
	"math/rand"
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
	pokedex map[string]api.PokemonData
}

func startRepl(cache *pokecache.Cache) {
	urlConfig := config{
		next: "",
		previous: "",
		cache: cache,
		pokedex: map[string]api.PokemonData{},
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
		"explore": {
			name: "explore",
			description: "explores the area and lists all pokemon found",
			callback: commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Tries to catch the specified pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect",
			description: "Inspects a caught pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Lists all pokemon that you have caught",
			callback: commandPokedex,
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

func commandCatch(configPointer *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("you need to name a pokemon to catch")
		return nil
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	url := "https://pokeapi.co/api/v2/pokemon/" + args[0]
	pokemonData := api.GetPokemonData(url, configPointer.cache)
	baseExp := pokemonData.BaseExperience
	rng := rand.Intn(baseExp + 1)
	_, ok := configPointer.pokedex[args[0]]
	if rng >= baseExp / 2 {
		fmt.Printf("%s was caught!\n", args[0])
		if !ok {
			configPointer.pokedex[args[0]] = pokemonData
		}
	} else {
		fmt.Printf("%s escaped!\n", args[0])
	}
	return nil
}

func commandInspect(configPointer *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("you need to name a pokemon to inspect")
		return nil
	}
	value, ok := configPointer.pokedex[args[0]]
	if ok {
		fmt.Printf("Name: %v\n", value.Name)
		fmt.Printf("Height: %v\n", value.Height)
		fmt.Printf("Weight: %v\n", value.Weight)
		fmt.Printf("Stats:\n")
		for _, stat := range value.Stats {
			fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Printf("Types:\n")
		for _, types := range value.Types {
			fmt.Printf("  - %v\n", types.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
	return nil
}

func commandPokedex(configPointer *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for key, _ := range configPointer.pokedex {
		fmt.Printf(" - %s\n", key)
	}
	return nil
}