package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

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

	// Generate generate.go
	generateGoContent := fmt.Sprintf(`//go:build tools

package %s

//go:generate go run github.com/mackee/go-sqlla/v3/cmd/sqlla generate --dialect=%s .

// Alternative for Go 1.24+:
// First: go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla
// Then: go generate can use: go tool sqlla generate --dialect=%s .
`, cmd.Package, cmd.Dialect, cmd.Dialect)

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

	fmt.Printf("✅ Created sqlla project in %s/\n", cmd.Directory)
	fmt.Printf("📁 Package: %s\n", cmd.Package)
	fmt.Printf("🗄️  Dialect: %s\n", cmd.Dialect)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", cmd.Directory)
	fmt.Println("  go generate")
	fmt.Println()
	fmt.Println("Or use Go 1.24 tool integration:")
	fmt.Println("  go get -tool github.com/mackee/go-sqlla/v3/cmd/sqlla")
	fmt.Printf("  cd %s && go tool sqlla generate .\n", cmd.Directory)

	return nil
}
