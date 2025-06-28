package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInit(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	defer os.Chdir(originalDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("Failed to change to temp directory: %v", err)
	}

	t.Run("Error when go.mod does not exist", func(t *testing.T) {
		cmd := InitCmd{
			Directory: "testdir",
			Package:   "record",
			Dialect:   "mysql",
		}

		err := runInit(cmd)
		if err == nil {
			t.Fatal("Expected error when go.mod does not exist")
		}

		if !strings.Contains(err.Error(), "go.mod not found") {
			t.Errorf("Expected error about go.mod, got: %v", err)
		}
	})

	// Create go.mod for subsequent tests
	goModContent := `module testproject

go 1.22
`
	if err := os.WriteFile("go.mod", []byte(goModContent), 0644); err != nil {
		t.Fatalf("Failed to create go.mod: %v", err)
	}

	t.Run("Successful init with default values", func(t *testing.T) {
		cmd := InitCmd{
			Directory: "record",
			Package:   "record",
			Dialect:   "mysql",
		}

		err := runInit(cmd)
		if err != nil {
			t.Fatalf("runInit failed: %v", err)
		}

		// Check directory was created
		if _, err := os.Stat("record"); os.IsNotExist(err) {
			t.Fatal("Directory 'record' was not created")
		}

		// Check generate.go was created
		generateGoPath := filepath.Join("record", "generate.go")
		generateGoContent, err := os.ReadFile(generateGoPath)
		if err != nil {
			t.Fatalf("Failed to read generate.go: %v", err)
		}

		expectedGenerate := `//go:build tools

package record

//go:generate go run github.com/mackee/go-sqlla/v3/cmd/sqlla generate --dialect=mysql .

// Alternative for Go 1.24+:
// First: go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla
// Then: go generate can use: go tool sqlla generate --dialect=mysql .
`
		if string(generateGoContent) != expectedGenerate {
			t.Errorf("generate.go content mismatch.\nExpected:\n%s\nGot:\n%s", expectedGenerate, string(generateGoContent))
		}

		// Check user.go was created
		userGoPath := filepath.Join("record", "user.go")
		userGoContent, err := os.ReadFile(userGoPath)
		if err != nil {
			t.Fatalf("Failed to read user.go: %v", err)
		}

		userGoStr := string(userGoContent)
		if !strings.Contains(userGoStr, "package record") {
			t.Error("user.go should contain 'package record'")
		}
		if !strings.Contains(userGoStr, "//sqlla:table users") {
			t.Error("user.go should contain sqlla table annotation")
		}
		if !strings.Contains(userGoStr, "type User struct") {
			t.Error("user.go should contain User struct")
		}
	})

	t.Run("Init with custom package and dialect", func(t *testing.T) {
		cmd := InitCmd{
			Directory: "models",
			Package:   "domain",
			Dialect:   "postgresql",
		}

		err := runInit(cmd)
		if err != nil {
			t.Fatalf("runInit failed: %v", err)
		}

		// Check generate.go with custom values
		generateGoPath := filepath.Join("models", "generate.go")
		generateGoContent, err := os.ReadFile(generateGoPath)
		if err != nil {
			t.Fatalf("Failed to read generate.go: %v", err)
		}

		generateGoStr := string(generateGoContent)
		if !strings.Contains(generateGoStr, "package domain") {
			t.Error("generate.go should contain 'package domain'")
		}
		if !strings.Contains(generateGoStr, "--dialect=postgresql") {
			t.Error("generate.go should contain postgresql dialect")
		}

		// Check user.go with custom package
		userGoPath := filepath.Join("models", "user.go")
		userGoContent, err := os.ReadFile(userGoPath)
		if err != nil {
			t.Fatalf("Failed to read user.go: %v", err)
		}

		if !strings.Contains(string(userGoContent), "package domain") {
			t.Error("user.go should contain 'package domain'")
		}
	})

	t.Run("Directory already exists", func(t *testing.T) {
		// Create directory first
		if err := os.MkdirAll("existing", 0755); err != nil {
			t.Fatalf("Failed to create existing directory: %v", err)
		}

		cmd := InitCmd{
			Directory: "existing",
			Package:   "record",
			Dialect:   "mysql",
		}

		// Should not fail even if directory exists
		err := runInit(cmd)
		if err != nil {
			t.Fatalf("runInit should not fail when directory exists: %v", err)
		}
	})
}