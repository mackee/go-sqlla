package update_test

import (
	"os"
	"testing"
	"time"

	utils "github.com/mackee/go-sqlla/examples/utils"
	update "github.com/mackee/go-sqlla/v2/docs/examples/basic/update"
)

func TestUpdateUser(t *testing.T) {
	schemaBytes, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("schema.sql not found. Run 'go generate' first: %v", err)
	}
	db, cleanup, err := utils.SetupTestSQLiteDB(t, string(schemaBytes))
	if err != nil {
		t.Fatalf("Failed to setup test DB: %v", err)
	}
	defer cleanup()

	now := time.Now().Round(time.Second)

	user := update.User{
		Name:      "Alice",
		Email:     "alice@example.com",
		Age:       28,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	t.Run("Update user with ToSql", func(t *testing.T) {
		// まずユーザーを挿入
		insertQuery := update.NewUserSQL().Insert().
			ValueName(user.Name).
			ValueEmail(user.Email).
			ValueAge(user.Age).
			ValueIsActive(user.IsActive).
			ValueCreatedAt(user.CreatedAt).
			ValueUpdatedAt(user.UpdatedAt)
		query, args, err := insertQuery.ToSql()
		if err != nil {
			t.Fatalf("Failed to build insert SQL: %v", err)
		}
		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatalf("Failed to insert user: %v", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("Failed to get last insert ID: %v", err)
		}

		// UPDATE: Name, Age, IsActive を変更
		updateQuery := update.NewUserSQL().Update().
			SetName("AliceUpdated").
			SetAge(99).
			SetIsActive(false).
			WhereID(id)
		_, err = updateQuery.Exec(db)
		if err != nil {
			t.Fatalf("Failed to update user: %v", err)
		}

		// SELECTして検証
		updatedUser, err := update.NewUserSQL().Select().ID(id).Single(db)
		if err != nil {
			t.Fatalf("Failed to select updated user: %v", err)
		}
		if updatedUser.Name != "AliceUpdated" {
			t.Errorf("Expected name 'AliceUpdated', got '%s'", updatedUser.Name)
		}
		if updatedUser.Age != 99 {
			t.Errorf("Expected age 99, got %d", updatedUser.Age)
		}
		if updatedUser.IsActive != false {
			t.Errorf("Expected IsActive false, got %v", updatedUser.IsActive)
		}
	})

	t.Run("Update user with ORM-style ExecContext", func(t *testing.T) {
		// まずユーザーをExecContextで挿入し、row objectを取得
		insertQuery := update.NewUserSQL().Insert().
			ValueName("Charlie").
			ValueEmail("charlie@example.com").
			ValueAge(50).
			ValueIsActive(true).
			ValueCreatedAt(now).
			ValueUpdatedAt(now)
		userInserted, err := insertQuery.ExecContext(t.Context(), db)
		if err != nil {
			t.Fatalf("Failed to insert user with ExecContext: %v", err)
		}

		// row objectのUpdate()メソッドで値を変更（PKは自動でWHEREに入る）
		updateQuery := userInserted.Update().
			SetName("CharlieUpdated").
			SetAge(77).
			SetIsActive(false)
		updatedRows, err := updateQuery.ExecContext(t.Context(), db)
		if err != nil {
			t.Fatalf("Failed to update user with ORM-style ExecContext: %v", err)
		}
		if len(updatedRows) != 1 {
			t.Fatalf("Expected 1 updated row, got %d", len(updatedRows))
		}
		updatedUser := updatedRows[0]
		if updatedUser.Name != "CharlieUpdated" {
			t.Errorf("Expected name 'CharlieUpdated', got '%s'", updatedUser.Name)
		}
		if updatedUser.Age != 77 {
			t.Errorf("Expected age 77, got %d", updatedUser.Age)
		}
		if updatedUser.IsActive != false {
			t.Errorf("Expected IsActive false, got %v", updatedUser.IsActive)
		}
	})
}
