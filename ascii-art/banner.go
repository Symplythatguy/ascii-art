package main

import(
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	// It reads the file
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	// Then split into lines
	lines := strings.Split(string(content), "\n")

	// Creates an empty map
	characters := make(map[rune][]string)

	// Loop through lines in groups of 9
	for i:= 0; i < len(lines); i += 9 {
		// Get the character this group belongs to
		char := rune(32 + i/9)

		// get the 8 lines of art for this character
		artLines := lines[i+1 : i+9]

		// Store in map
		characters[char] = artLines
	}

	return characters, nil
}