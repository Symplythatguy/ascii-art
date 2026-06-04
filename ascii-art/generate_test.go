package main

import(
	"testing"
)

func TestGenerateArtEmpty(t *testing.T) {
	chars, _ := LoadBanner("standard.txt")
	result := GenerateArt("", chars)
	if result != "" {
		t.Errorf("Expected empty string but got '%s'", result)
	}
}

func TestGenerateArtHi(t *testing.T) {
	chars, _ := LoadBanner("standard.txt")
	result := GenerateArt("Hi", chars)
	if result == "" {
		t.Errorf("Expected ASCII art but got empty string")
	}
}

func TestGenerateArtNewline(t *testing.T) {
	chars, _ := LoadBanner("standard.txt")
	result := GenerateArt("\\n", chars)
	if result != "\n" {
		t.Errorf("Expected one blank line but got '%s'", result)
	}
}

func TestGenerateArtDoubleNewline(t *testing.T) {
	chars, _ := LoadBanner("standard.txt")
	result := GenerateArt("A\\n\\nB", chars)
	if result == "" {
		t.Errorf("Expected ASCII art but got empty string")
	}
}