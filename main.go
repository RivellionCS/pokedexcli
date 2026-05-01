package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Hello, World!")
}

func cleanInput(text string) []string {
	filteredText := strings.ToLower(strings.TrimSpace(text)) 
	textSlice := strings.Split(filteredText, " ")
	return textSlice
}