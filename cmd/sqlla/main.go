package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/mackee/go-sqlla/v3"
)

// Version is set by the linker in release binaries.
var Version string

// version returns the linker-provided version, or the module version recorded by
// the go command for binaries built with go tool, go install or go run.
func version(info *debug.BuildInfo) string {
	if Version != "" {
		return Version
	}
	if info == nil || info.Main.Version == "" {
		return "unknown"
	}
	return info.Main.Version
}

// modulePath is this module's import path. Scaffolded code refers to it, so it
// has to be updated together with the major version in go.mod.
const modulePath = "github.com/mackee/go-sqlla/v3"

// minGoMajor and minGoMinor are the oldest Go release sqlla supports.
const (
	minGoMajor = 1
	minGoMinor = 26
)

type CLI struct {
	Version  versionFlag `help:"show this version"`
	Generate GenerateCmd `cmd:"" default:"withargs" help:"Generate SQL builder code (default)"`
	Init     InitCmd     `cmd:"" help:"Initialize sqlla in a directory"`
}

// versionFlag prints the version while kong is still resolving the command
// line, so that --version works without the arguments generate requires.
type versionFlag bool

func (versionFlag) BeforeReset(app *kong.Kong) error {
	fmt.Fprintln(app.Stdout, "sqlla - Type safe, reflect free, generative SQL Builder + ORM-like methods")
	info, _ := debug.ReadBuildInfo()
	fmt.Fprintf(app.Stdout, "version %s\n", version(info))
	app.Exit(0)
	return nil
}

type GenerateCmd struct {
	From    []string `help:"source file path" env:"GOFILE" arg:"" required:""`
	DirAll  bool     `help:"generate all files in the directory" env:"SQLLA_GENERATE_DIR_ALL" default:"false"`
	Ext     string   `help:"file extension" env:"SQLLA_GENERATE_FILE_EXT" default:".gen.go"`
	Plugins []string `help:"additional plugin files. allow asterisk(*) and multiple values" name:"plugins" env:"SQLLA_TEMPLATE_FILES"`
	Dialect string   `help:"SQL Dialect" env:"SQLLA_DIALECT" enum:"mysql,sqlite,postgresql" default:"mysql"`
}

func (c *GenerateCmd) Run() error {
	opts := sqlla.Options{
		From:    c.From,
		DirAll:  c.DirAll,
		Ext:     c.Ext,
		Plugins: c.Plugins,
		Dialect: c.Dialect,
	}
	if err := sqlla.Run(opts); err != nil {
		return fmt.Errorf("failed to generate: %w", err)
	}
	return nil
}

type InitCmd struct {
	Directory string `arg:"" help:"Directory to initialize"`
	Package   string `help:"Package name" default:"record"`
	Dialect   string `help:"SQL Dialect" enum:"mysql,sqlite,postgresql" default:"mysql"`
}

func (c *InitCmd) Run() error {
	return runInit(*c)
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("sqlla"),
		kong.Description("Type safe, reflect free, generative SQL Builder + ORM-like methods"),
	)

	if err := ctx.Run(); err != nil {
		slog.Error("occurred error", slog.Any("error", err))
		os.Exit(1)
	}
}

func runInit(cmd InitCmd) error {
	major, minor, err := getGoVersion()
	if err != nil {
		return fmt.Errorf("failed to detect the Go version of the current module: %w", err)
	}
	if major < minGoMajor || (major == minGoMajor && minor < minGoMinor) {
		return fmt.Errorf("sqlla requires Go %d.%d or later, but go.mod declares go %d.%d", minGoMajor, minGoMinor, major, minor)
	}

	if err := os.MkdirAll(cmd.Directory, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", cmd.Directory, err)
	}

	// The directive lives in a file without build constraints, otherwise
	// go generate skips it. --dir-all makes sqlla pick up every table in the
	// package instead of only the file that holds the directive.
	//
	// Keep the directive out of the raw string: go generate would run a line
	// that starts with it, even inside a string literal.
	directive := "//go:generate go tool sqlla generate --dialect=" + cmd.Dialect + " --dir-all"
	generateGoContent := fmt.Sprintf(`package %s

// Register the sqlla command in go.mod once with:
//
//	go get -tool %s/cmd/sqlla

%s
`, cmd.Package, modulePath, directive)

	generateGoPath := filepath.Join(cmd.Directory, "generate.go")
	if err := os.WriteFile(generateGoPath, []byte(generateGoContent), 0644); err != nil {
		return fmt.Errorf("failed to write generate.go: %w", err)
	}

	// Generate user.go (sample table)
	userGoContent := fmt.Sprintf(`package %s

import "time"

//sqlla:table users
type User struct {
	ID        int64     `+"`db:\"id,primarykey,autoincrement\"`"+`
	Name      string    `+"`db:\"name\"`"+`
	Email     string    `+"`db:\"email\"`"+`
	CreatedAt time.Time `+"`db:\"created_at\"`"+`
	UpdatedAt time.Time `+"`db:\"updated_at\"`"+`
}
`, cmd.Package)

	userGoPath := filepath.Join(cmd.Directory, "user.go")
	if err := os.WriteFile(userGoPath, []byte(userGoContent), 0644); err != nil {
		return fmt.Errorf("failed to write user.go: %w", err)
	}

	fmt.Printf("✅ Created sqlla project in %s/\n", cmd.Directory)
	fmt.Printf("📁 Package: %s\n", cmd.Package)
	fmt.Printf("🗄️  Dialect: %s\n", cmd.Dialect)
	fmt.Printf("🔧 Go version: %d.%d\n", major, minor)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  go get -tool %s/cmd/sqlla\n", modulePath)
	fmt.Printf("  go generate ./%s\n", strings.TrimPrefix(filepath.ToSlash(cmd.Directory), "./"))

	return nil
}

// goVersionRegex matches the version in a go directive, e.g. "go 1.26" or "go 1.26.0".
var goVersionRegex = regexp.MustCompile(`^go\s+(\d+)\.(\d+)`)

// getGoVersion reads the go directive of the go.mod in the current directory.
func getGoVersion() (major, minor int, err error) {
	file, err := os.Open("go.mod")
	if err != nil {
		if os.IsNotExist(err) {
			return 0, 0, fmt.Errorf("go.mod not found in current directory. Please run this command in a Go module root")
		}
		return 0, 0, fmt.Errorf("failed to open go.mod: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		matches := goVersionRegex.FindStringSubmatch(strings.TrimSpace(scanner.Text()))
		if matches == nil {
			continue
		}
		if major, err = strconv.Atoi(matches[1]); err != nil {
			return 0, 0, fmt.Errorf("invalid major version: %w", err)
		}
		if minor, err = strconv.Atoi(matches[2]); err != nil {
			return 0, 0, fmt.Errorf("invalid minor version: %w", err)
		}
		return major, minor, nil
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, fmt.Errorf("error reading go.mod: %w", err)
	}

	return 0, 0, fmt.Errorf("no go directive found in go.mod")
}
