package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateArgs_EmptyPrompt(t *testing.T) {
	err := validateArgs("", "somekey")
	if err == nil {
		t.Fatal("expected error for empty prompt, got nil")
	}
}

func TestValidateArgs_MissingAPIKey(t *testing.T) {
	err := validateArgs("a nice image", "")
	if err == nil {
		t.Fatal("expected error for missing API key, got nil")
	}
}

func TestValidateArgs_Valid(t *testing.T) {
	err := validateArgs("a nice image", "somekey")
	if err != nil {
		t.Fatalf("expected no error for valid args, got: %v", err)
	}
}

func TestOutputPath_NoExisting(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(dir)

	got := outputPath()
	if got != "image-001.png" {
		t.Fatalf("expected image-001.png, got %s", got)
	}
}

func TestOutputPath_Increments(t *testing.T) {
	dir := t.TempDir()
	orig, _ := os.Getwd()
	defer os.Chdir(orig)
	os.Chdir(dir)

	// create image-001.png and image-002.png
	os.WriteFile(filepath.Join(dir, "image-001.png"), []byte{}, 0644)
	os.WriteFile(filepath.Join(dir, "image-002.png"), []byte{}, 0644)

	got := outputPath()
	if got != "image-003.png" {
		t.Fatalf("expected image-003.png, got %s", got)
	}
}
