package main

import(
	"os"
	"strings"
	"testing"
)

func loadBanner(banner string) []string {
	content, _:= os.ReadFile(banner + ".txt")
	trimmed := strings.TrimPrefix(string(content), "\n")
	return strings.Split(trimmed, "\n\n")
}

func TestHello(t *testing.T) {
	characters := loadBanner("standard")
	result := asciiArt("Hello", characters)
	if result == "" {
		t.Errorf("Expected ASCII art but got empty string")
	}
}

func TestEmptyString(t *testing.T) {
	characters := loadBanner("standard")
	result := asciiArt("", characters)
	if result != "" {
		t.Errorf("Expected empty string but got '%s'", result)
	}
}

func TestNewLine(t *testing.T) {
	characters := loadBanner("standard")
	result := asciiArt("Hello\\nWorld", characters)
	if result == "" {
		t.Errorf("Expected ASCII art but got empty string")
	}
}
