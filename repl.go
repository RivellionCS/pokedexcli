package main

import "strings"

func cleanInput(text string) []string {
	filteredText := strings.ToLower(strings.TrimSpace(text)) 
	textSlice := strings.Split(filteredText, " ")
	return textSlice
}