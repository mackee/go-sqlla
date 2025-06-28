package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/mackee/go-sqlla/v2"
)

var Version string

type CLI struct {
	Version  bool         `help:"show this version"`
	Generate GenerateCmd `cmd:"" help:"Generate SQL builder code (default)"`
	Init     InitCmd      `cmd:"" help:"Initialize sqlla in a directory"`
}

type GenerateCmd struct {
	From    []string `help:"source file path" env:"GOFILE" arg:"" required:""`
	DirAll  bool     `help:"generate all files in the directory" env:"SQLLA_GENERATE_DIR_ALL" default:"false"`
	Ext     string   `help:"file extension" env:"SQLLA_GENERATE_FILE_EXT" default:".gen.go"`
	Plugins []string `help:"additional plugin files. allow asterisk(*) and multiple values" name:"plugins" env:"SQLLA_TEMPLATE_FILES"`
	Dialect string   `help:"SQL Dialect" env:"SQLLA_DIALECT" enum:"mysql,sqlite,postgresql" default:"mysql"`
}

type InitCmd struct {
	Directory string `arg:"" help:"Directory to initialize"`
	Package   string `help:"Package name" default:"record"`
	Dialect   string `help:"SQL Dialect" enum:"mysql,sqlite,postgresql" default:"mysql"`
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli)

	if cli.Version {
		fmt.Println("sqlla - Type safe, reflect free, generative SQL Builder + ORM-like methods")
		fmt.Printf("version %s\n", Version)
		os.Exit(0)
	}

	switch ctx.Command() {
	case "generate <from>":
		opts := sqlla.Options{
			From:    cli.Generate.From,
			DirAll:  cli.Generate.DirAll,
			Ext:     cli.Generate.Ext,
			Plugins: cli.Generate.Plugins,
			Dialect: cli.Generate.Dialect,
		}
		if err := sqlla.Run(opts); err != nil {
			slog.Error("occurred error", slog.Any("error", err))
			os.Exit(1)
		}
	case "init <directory>":
		if err := runInit(cli.Init); err != nil {
			slog.Error("occurred error", slog.Any("error", err))
			os.Exit(1)
		}
	default:
		// Default to generate command for backward compatibility
		if len(os.Args) > 1 && os.Args[1] != "generate" && os.Args[1] != "init" {
			// Old style command line, convert to generate
			opts := sqlla.Options{
				From:    []string{os.Args[1]},
				DirAll:  false,
				Ext:     ".gen.go",
				Plugins: []string{},
				Dialect: "mysql",
			}
			if err := sqlla.Run(opts); err != nil {
				slog.Error("occurred error", slog.Any("error", err))
				os.Exit(1)
			}
		}
	}
}

func runInit(cmd InitCmd) error {
	// Check if go.mod exists in current directory
	if _, err := os.Stat("go.mod"); os.IsNotExist(err) {
		return fmt.Errorf("go.mod not found in current directory. Please run this command in a Go module root")
	}

	// Create directory
	if err := os.MkdirAll(cmd.Directory, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", cmd.Directory, err)
	}

	// Check Go version to determine the best approach
	useGoTool := isGo124OrLater()
	
	// Generate generate.go with version-appropriate content
	var generateGoContent string
	if useGoTool {
		generateGoContent = fmt.Sprintf(`//go:build tools

package %s

//go:generate go tool sqlla generate --dialect=%s .

// Note: This uses Go 1.24+ tool integration.
// Make sure to run: go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla
// 
// For Go 1.23 and earlier, use:
// //go:generate go run github.com/mackee/go-sqlla/v3/cmd/sqlla generate --dialect=%s .
`, cmd.Package, cmd.Dialect, cmd.Dialect)
	} else {
		generateGoContent = fmt.Sprintf(`//go:build tools

package %s

//go:generate go run github.com/mackee/go-sqlla/v3/cmd/sqlla generate --dialect=%s .

// Note: For Go 1.24+, you can use tool integration:
// First run: go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla
// Then use: go tool sqlla generate --dialect=%s .
`, cmd.Package, cmd.Dialect, cmd.Dialect)
	}

	generateGoPath := filepath.Join(cmd.Directory, "generate.go")
	if err := os.WriteFile(generateGoPath, []byte(generateGoContent), 0644); err != nil {
		return fmt.Errorf("failed to write generate.go: %w", err)
	}

	// Generate user.go (sample table)
	userGoContent := fmt.Sprintf(`package %s

import (
	"time"
)

//sqlla:table users
type User struct {
	ID        int64     ` + "`db:\"id,primarykey,autoincrement\"`" + `
	Name      string    ` + "`db:\"name\"`" + `
	Email     string    ` + "`db:\"email\"`" + `
	CreatedAt time.Time ` + "`db:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`db:\"updated_at\"`" + `
}
`, cmd.Package)

	userGoPath := filepath.Join(cmd.Directory, "user.go")
	if err := os.WriteFile(userGoPath, []byte(userGoContent), 0644); err != nil {
		return fmt.Errorf("failed to write user.go: %w", err)
	}

	// Get Go version info for display
	major, minor, versionErr := getGoVersion()
	goVersionStr := "unknown"
	if versionErr == nil {
		goVersionStr = fmt.Sprintf("%d.%d", major, minor)
	}
	
	fmt.Printf("✅ Created sqlla project in %s/\n", cmd.Directory)
	fmt.Printf("📁 Package: %s\n", cmd.Package)
	fmt.Printf("🗄️  Dialect: %s\n", cmd.Dialect)
	fmt.Printf("🔧 Go version: %s\n", goVersionStr)
	fmt.Println()
	
	if useGoTool {
		fmt.Println("🎉 Go 1.24+ detected! Using tool integration.")
		fmt.Println()
		fmt.Println("Next steps:")
		fmt.Println("  go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla")
		fmt.Printf("  cd %s\n", cmd.Directory)
		fmt.Println("  go generate")
		fmt.Println()
		fmt.Println("Alternative (manual):")
		fmt.Printf("  cd %s && go tool sqlla generate .\n", cmd.Directory)
	} else {
		fmt.Println("Next steps:")
		fmt.Printf("  cd %s\n", cmd.Directory)
		fmt.Println("  go generate")
		fmt.Println()
		fmt.Println("💡 Tip: Upgrade to Go 1.24+ for enhanced tool integration!")
	}

	return nil
}

// getGoVersion gets the Go version from go.mod file
func getGoVersion() (major, minor int, err error) {
	// Read go.mod file directly
	goModPath := "go.mod"
	if _, err := os.Stat(goModPath); os.IsNotExist(err) {
		return 0, 0, fmt.Errorf("go.mod not found")
	}
	
	file, err := os.Open(goModPath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to open go.mod: %w", err)
	}
	defer file.Close()
	
	// Regular expression to match "go 1.24" or "go 1.24.0"
	goVersionRegex := regexp.MustCompile(`^go\s+(\d+)\.(\d+)`)
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		matches := goVersionRegex.FindStringSubmatch(line)
		if len(matches) >= 3 {
			major, err = strconv.Atoi(matches[1])
			if err != nil {
				return 0, 0, fmt.Errorf("invalid major version: %w", err)
			}
			
			minor, err = strconv.Atoi(matches[2])
			if err != nil {
				return 0, 0, fmt.Errorf("invalid minor version: %w", err)
			}
			
			return major, minor, nil
		}
	}
	
	if err := scanner.Err(); err != nil {
		return 0, 0, fmt.Errorf("error reading go.mod: %w", err)
	}
	
	// Default to 1.21 if no version specified
	return 1, 21, nil
}

// isGo124OrLater checks if the Go version is 1.24 or later
func isGo124OrLater() bool {
	major, minor, err := getGoVersion()
	if err != nil {
		// If we can't determine the version, assume older version
		return false
	}
	
	return major > 1 || (major == 1 && minor >= 24)
}
