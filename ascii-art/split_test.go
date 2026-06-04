package main

import(
	"testing"
)

func TestSplitInputHelloThere(t *testing.T) {
	result := SplitInput("Hello\\nThere")
	if len(result) != 2 {
		t.Errorf("Expected 2 parts but got %d", len(result))
	}
	if result[0] != "Hello" {
		t.Errorf("Expected 'Hello but got '%s'", result[0])
	}
	if result[1] != "There" {
		t.Errorf("Expected 'There' but got '%s'", result[1] )
	}
}

func TestSplitInputDoubleNewLine(t *testing.T) {
	result := SplitInput("Hello\\n\\nThere")
	if len(result) != 3 {
		t.Errorf("Expected 3 parts but got %d", len(result))
	}
	if result[1] != "" {
		t.Errorf("Expected empty string but got '%s'", result[1])
	}
}

func TestSplitInputnoNewLine(t *testing.T) {
	result := SplitInput("Hello")
	if len(result) != 1 {
		t.Errorf("Expected 1 part but got %d", len(result))
	}
}

func TestSplitInputEmpty(t *testing.T) {
	result := SplitInput("")
	if len(result) != 1 {
		t.Errorf("Expected 1 part but got %d", len(result))
	}
}