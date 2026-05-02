package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	filteredText := strings.ToLower(strings.TrimSpace(text)) 
	textSlice := strings.Split(filteredText, " ")
	return textSlice
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleanedText := strings.ToLower(strings.TrimSpace(text))
		word := strings.Split(cleanedText, " ")[0]
		fmt.Printf("Your command was: %s\n", word)
	}
}