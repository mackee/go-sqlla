package delete_test

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	utils "github.com/mackee/go-sqlla/examples/utils"
	del "github.com/mackee/go-sqlla/v2/docs/examples/basic/delete"
)

func TestDeleteUser(t *testing.T) {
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

	user := del.User{
		Name:      "Bob",
		Email:     "bob@example.com",
		Age:       35,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	t.Run("Delete user with ToSql", func(t *testing.T) {
		// まずユーザーを挿入
		insertQuery := del.NewUserSQL().Insert().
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
		result, err := db.ExecContext(t.Context(), query, args...)
		if err != nil {
			t.Fatalf("Failed to insert user: %v", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("Failed to get last insert ID: %v", err)
		}

		// DELETE: ユーザーを削除
		deleteQuery, deleteArgs, err := del.NewUserSQL().Delete().ID(id).ToSql()
		if err != nil {
			t.Fatalf("Failed to build delete SQL: %v", err)
		}
		if _, err = db.ExecContext(t.Context(), deleteQuery, deleteArgs...); err != nil {
			t.Fatalf("Failed to delete user: %v", err)
		}

		// SELECTして存在しないことを検証
		existsQuery, existsArgs, err := del.NewUserSQL().Select().ID(id).ToSql()
		if err != nil {
			t.Fatalf("Failed to build select SQL: %v", err)
		}
		if row := db.QueryRowContext(t.Context(), existsQuery, existsArgs...); !errors.Is(row.Scan(), sql.ErrNoRows) {
			t.Errorf("Expected error when selecting deleted user, but got none %s", row.Err())
		}
	})

	t.Run("Delete user with ORM-style ExecContext", func(t *testing.T) {
		// まずユーザーをExecContextで挿入し、row objectを取得
		insertQuery := del.NewUserSQL().Insert().
			ValueName("Eve").
			ValueEmail("eve@example.com").
			ValueAge(40).
			ValueIsActive(true).
			ValueCreatedAt(now).
			ValueUpdatedAt(now)
		userInserted, err := insertQuery.ExecContext(t.Context(), db)
		if err != nil {
			t.Fatalf("Failed to insert user with ExecContext: %v", err)
		}

		// row objectのDelete()メソッドで削除（PKは自動でWHEREに入る）
		if _, err = userInserted.DeleteContext(t.Context(), db); err != nil {
			t.Fatalf("Failed to delete user with ORM-style Delete: %v", err)
		}

		// SELECTして存在しないことを検証
		if _, err = del.NewUserSQL().Select().ID(userInserted.ID).SingleContext(t.Context(), db); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("Expected error when selecting deleted user, but got none")
		}
	})
}
