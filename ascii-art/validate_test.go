package main

import(
	"testing"
)

func TestValidateInputValid(t *testing.T) {
	r, err := ValidateInput("Hello!")
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
	if r != 0 {
		t.Errorf("Expected 0 but got %v", r)
	}
}

func TestValidateInputInvalid(t *testing.T) {
	r, err := ValidateInput("héllo")
	if err == nil {
		t.Errorf("Expected error but got nil")
	}
	if r != 'é' {
		t.Errorf("Expected 'é' but got %v", r)
	}
}

func TestValidateInputControlChar(t *testing.T) {
	r, err := ValidateInput("")
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
	if r != 0 {
		t.Errorf("Expected 0 but got %v", r)
	}
}