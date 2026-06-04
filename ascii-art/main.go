package main

import (
	"fmt"
	"os"
	"strings"
)

// This function converts a word to ASCII art
func asciiArt(word string, characters[]string) string {
	//It handles empty string
	if word == "" {
		return ""
	}

	result := ""
	words := SplitInput(word)

	for _, w := range words {
		var allLines [][]string
		for _, letter := range w {
			position := int(letter) - 32
			lines := strings.Split(characters[position], "\n")
			allLines = append(allLines, lines)
		}

		for lineNum := 0; lineNum < 8; lineNum++ {
			for _, lines := range allLines {
				result += lines[lineNum]
			}
			result += "\n"
		}
	}
	return result
}

func main() {
	// To check if an argument was provided
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [string]")
		return
	}

	if len(os.Args) > 3 {
		fmt.Println("Usage: go run main.go [string] [banner]")
		return
	}

	// To get the input word
	word := os.Args[1]

	//Default to standard banner, or use second argument if provided
	banner := "standard"
	if len(os.Args) > 2 {
		banner = os.Args[2]
	}

	// Load the banner file
	bannerMap, err := LoadBanner(banner + ".txt")
	if err != nil {
		fmt.Println("Sorry! Invalid banner.")
		return
	}

	// Handle empty string
	if word == "" {
		return
	}

	// Validate input characters
	r, err := ValidateInput(word)
	if err != nil {
		fmt.Printf("Error: Unsupported character '%c'\n", r)
		return
	}

	fmt.Print(GenerateArt(word, bannerMap))
}