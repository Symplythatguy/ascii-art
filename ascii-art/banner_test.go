package main

import(
	"testing"
)

func TestLoadBannerStandard(t *testing.T) {
	chars, err := LoadBanner("standard.txt")
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
	if len(chars) != 95 {
		t.Errorf("Expected 95 characters but got %d", len(chars))
	}
}

func TestLoadBannerNotFound(t *testing.T) {
	_, err := LoadBanner("notfound.txt")
	if err == nil {
		t.Errorf("Expected error but got nil")
	}
}

func TestLoadBannerSpace(t *testing.T) {
	chars, _:= LoadBanner("standard.txt")
	if len(chars[' ']) != 8 {
		t.Errorf("Expected 8 lines for space but got %d", len(chars[' ']))
	}
}