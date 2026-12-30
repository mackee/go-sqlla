package main

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"runtime/debug"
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

	t.Run("Error when go.mod declares an unsupported version", func(t *testing.T) {
		writeGoMod(t, "go 1.24\n")

		cmd := InitCmd{
			Directory: "oldgo",
			Package:   "record",
			Dialect:   "mysql",
		}

		err := runInit(cmd)
		if err == nil {
			t.Fatal("Expected error when go.mod declares go 1.24")
		}
		if !strings.Contains(err.Error(), "requires Go 1.26 or later") {
			t.Errorf("Expected error about the minimum Go version, got: %v", err)
		}
	})

	t.Run("Error when go.mod has no go directive", func(t *testing.T) {
		writeGoMod(t, "")

		cmd := InitCmd{
			Directory: "nodirective",
			Package:   "record",
			Dialect:   "mysql",
		}

		err := runInit(cmd)
		if err == nil {
			t.Fatal("Expected error when go.mod has no go directive")
		}
		if !strings.Contains(err.Error(), "no go directive") {
			t.Errorf("Expected error about the missing go directive, got: %v", err)
		}
	})

	// Create a supported go.mod for the remaining tests
	writeGoMod(t, "go 1.26\n")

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

		expectedGenerate := `package record

// Register the sqlla command in go.mod once with:
//
//	go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla

` + "//go:generate go tool sqlla generate --dialect=mysql --dir-all\n"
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
		if !strings.Contains(userGoStr, "`db:\"id,primarykey,autoincrement\"`") {
			t.Error("user.go should contain the primary key column tag")
		}
	})

	t.Run("Generated files are gofmt clean", func(t *testing.T) {
		cmd := InitCmd{
			Directory: "formatted",
			Package:   "formatted",
			Dialect:   "mysql",
		}

		if err := runInit(cmd); err != nil {
			t.Fatalf("runInit failed: %v", err)
		}

		for _, name := range []string{"generate.go", "user.go"} {
			path := filepath.Join("formatted", name)
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("Failed to read %s: %v", name, err)
			}
			formatted, err := format.Source(src)
			if err != nil {
				t.Fatalf("%s is not valid Go source: %v", name, err)
			}
			if !bytes.Equal(src, formatted) {
				t.Errorf("%s is not gofmt clean.\nExpected:\n%s\nGot:\n%s", name, formatted, src)
			}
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

func TestGetGoVersion(t *testing.T) {
	tests := []struct {
		name      string
		directive string
		major     int
		minor     int
	}{
		{name: "major and minor", directive: "go 1.26\n", major: 1, minor: 26},
		{name: "with patch version", directive: "go 1.27.1\n", major: 1, minor: 27},
		{name: "future major", directive: "go 2.0\n", major: 2, minor: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chdirTemp(t)
			writeGoMod(t, tt.directive)

			major, minor, err := getGoVersion()
			if err != nil {
				t.Fatalf("getGoVersion failed: %v", err)
			}
			if major != tt.major || minor != tt.minor {
				t.Errorf("got %d.%d, want %d.%d", major, minor, tt.major, tt.minor)
			}
		})
	}
}

// chdirTemp moves into a fresh temporary directory for the duration of the test.
func chdirTemp(t *testing.T) {
	t.Helper()
	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current directory: %v", err)
	}
	t.Cleanup(func() { os.Chdir(originalDir) })
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatalf("Failed to change to temp directory: %v", err)
	}
}

// writeGoMod writes a go.mod holding the given directive into the current directory.
func writeGoMod(t *testing.T, directive string) {
	t.Helper()
	content := "module testproject\n\n" + directive
	if err := os.WriteFile("go.mod", []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create go.mod: %v", err)
	}
}

func TestVersion(t *testing.T) {
	recorded := &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v3.0.0"}}
	tests := []struct {
		name   string
		linker string
		info   *debug.BuildInfo
		want   string
	}{
		{name: "linker version takes precedence", linker: "v3.1.0", info: recorded, want: "v3.1.0"},
		{name: "module version", info: recorded, want: "v3.0.0"},
		{name: "no module version", info: &debug.BuildInfo{}, want: "unknown"},
		{name: "no build info", want: "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := Version
			t.Cleanup(func() { Version = original })
			Version = tt.linker
			if got := version(tt.info); got != tt.want {
				t.Errorf("version() = %q, want %q", got, tt.want)
			}
		})
	}
}
