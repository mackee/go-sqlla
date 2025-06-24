package tabledefinition_test

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/mackee/go-sqlla/v2"
	tabledefinition "github.com/mackee/go-sqlla/v2/docs/examples/basic/table_definition"
	_ "github.com/mattn/go-sqlite3"
)

func setupDB(t *testing.T) (*sql.DB, func()) {
	// Create a temporary SQLite database file
	tmpfile, err := os.CreateTemp("", "sqlla-example-*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpfile.Close()
	dbPath := tmpfile.Name()

	// Open the database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		os.Remove(dbPath)
		t.Fatalf("Failed to open database: %v", err)
	}

	// Create the schema using the generated SQL
	schemaBytes, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("schema.sql not found. Run 'go generate' first: %v", err)
	}

	// Execute the schema SQL
	_, err = db.Exec(string(schemaBytes))
	if err != nil {
		os.Remove(dbPath)
		db.Close()
		t.Fatalf("Failed to execute schema SQL: %v", err)
	}

	// Return the database and a cleanup function
	return db, func() {
		db.Close()
		os.Remove(dbPath)
	}
}

// TestTableDefinition demonstrates how go-sqlla provides type-safe struct definitions
// that can be used to generate both SQL schemas and query builders
func TestTableDefinition(t *testing.T) {
	db, cleanup := setupDB(t)
	defer cleanup()

	// Current time for test
	now := time.Now().Round(time.Second)

	// Create a user instance
	user := tabledefinition.User{
		Name:      "John Doe",
		Email:     "john@example.com",
		Age:       30,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Test 1: Insert using go-sqlla's generated code
	t.Run("Insert with sqlla", func(t *testing.T) {
		// Create an insert query using the generated builder
		insertQuery := tabledefinition.NewUsersSQL().Insert().
			ValueName(user.Name).
			ValueEmail(user.Email).
			ValueAge(user.Age).
			ValueIsActive(user.IsActive).
			ValueCreatedAt(user.CreatedAt).
			ValueUpdatedAt(user.UpdatedAt)

		// Generate SQL and arguments
		query, args, err := insertQuery.ToSql()
		if err != nil {
			t.Fatalf("Failed to build insert SQL: %v", err)
		}

		t.Logf("Generated SQL: %s", query)
		t.Logf("Arguments: %v", args)

		// Execute the query
		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatalf("Failed to insert user: %v", err)
		}

		// Get the inserted ID
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("Failed to get last insert ID: %v", err)
		}

		if id <= 0 {
			t.Errorf("Expected positive ID, got %d", id)
		}
	})

	// Test 2: Select using go-sqlla's generated code
	t.Run("Select with sqlla", func(t *testing.T) {
		// Create a select query using the generated builder
		selectQuery := tabledefinition.NewUsersSQL().Select().
			Email(user.Email)

		// Generate SQL and arguments
		query, args, err := selectQuery.ToSql()
		if err != nil {
			t.Fatalf("Failed to build select SQL: %v", err)
		}

		t.Logf("Generated SQL: %s", query)
		t.Logf("Arguments: %v", args)

		// Execute the query
		row := db.QueryRow(query, args...)
		
		// Use the generated Scan method to scan into a User struct
		fetchedUser, err := selectQuery.Scan(row)
		if err != nil {
			t.Fatalf("Failed to scan user: %v", err)
		}

		// Verify the user data
		if fetchedUser.ID <= 0 {
			t.Errorf("Expected positive ID, got %d", fetchedUser.ID)
		}
		if fetchedUser.Name != user.Name {
			t.Errorf("Expected name '%s', got '%s'", user.Name, fetchedUser.Name)
		}
		if fetchedUser.Email != user.Email {
			t.Errorf("Expected email '%s', got '%s'", user.Email, fetchedUser.Email)
		}
		if fetchedUser.Age != user.Age {
			t.Errorf("Expected age %d, got %d", user.Age, fetchedUser.Age)
		}
		if fetchedUser.IsActive != user.IsActive {
			t.Errorf("Expected IsActive %v, got %v", user.IsActive, fetchedUser.IsActive)
		}
	})

	// Test 3: Demonstrate type safety with compile-time checks
	t.Run("Type safety demonstration", func(t *testing.T) {
		// The following would cause compile-time errors if uncommented:
		// tabledefinition.NewUsersSQL().Select().EmailEQ(123) // Type error: EmailEQ expects string
		// tabledefinition.NewUsersSQL().Select().AgeEQ("30") // Type error: AgeEQ expects int

		// Correct usage with proper types
		q1 := tabledefinition.NewUsersSQL().Select().Email("test@example.com")
		q2 := tabledefinition.NewUsersSQL().Select().Age(25)
		q3 := tabledefinition.NewUsersSQL().Select().IsActive(true)

		// Demonstrate method chaining with type safety
		complexQuery := tabledefinition.NewUsersSQL().Select().
			Age(18, sqlla.OpGreater).
			Email("%@example.com", sqlla.OpLike).
			OrderByCreatedAt(sqlla.Desc).
			Limit(10)

		// Just to avoid unused variable warnings
		_, _, _ = q1, q2, q3
		_, _, _ = complexQuery.ToSql()
	})
}
