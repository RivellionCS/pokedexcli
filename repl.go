package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name string
	description string
	callback func(*config) error
}

type config struct {
	next string
	previous string
}

type pokeMap struct {
	Count int `json:"count"`
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []struct {
		Name string `json:"name"`
		URL string `json:"url"`
	} `json:"results"`
}


func cleanInput(text string) []string {
	filteredText := strings.ToLower(strings.TrimSpace(text)) 
	textSlice := strings.Split(filteredText, " ")
	return textSlice
}

func startRepl() {
	urlConfig := config{
		next: "",
		previous: "",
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
	res, err := http.Get(mapUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
	}
	
	mapList := pokeMap{}
	err = json.Unmarshal(body, &mapList)
	if err != nil {
		fmt.Println(err)
	}
	configPointer.next = mapList.Next
	configPointer.previous = mapList.Previous
	for _, item := range mapList.Results {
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
	res, err := http.Get(mapUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
	}
	
	mapList := pokeMap{}
	err = json.Unmarshal(body, &mapList)
	if err != nil {
		fmt.Println(err)
	}
	configPointer.next = mapList.Next
	configPointer.previous = mapList.Previous
	for _, item := range mapList.Results {
		fmt.Println(item.Name)
	}
	return nil
}