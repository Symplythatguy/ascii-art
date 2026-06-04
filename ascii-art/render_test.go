package main

import(
	"testing"
)

func TestRenderLineHi(t *testing.T) {
	chars, _:= LoadBanner("standard.txt")
	rows := RenderLine("Hi", chars)
	if len(rows) != 8 {
		t.Errorf("Expected 8 rows but got %d", len(rows))
	}
}

func TestRenderLineEmpty(t *testing.T) {
	chars, _:= LoadBanner("standard.txt")
	rows := RenderLine("", chars)
	if len(rows) != 8 {
		t.Errorf("Expected 8 rows but got %d", len(rows))
	}
	for i, row := range rows {
		if row != "" {
			t.Errorf("Expected empty string at row %d but got '%s'", i, row)
		}
	}
}

func TestRenderLineSpace(t *testing.T) {
	chars, _ := LoadBanner("standard.txt")
	rows := RenderLine(" ", chars)
	if len(rows) != 8 {
		t.Errorf("Expected 8 rows but got %d", len(rows))
	}
}