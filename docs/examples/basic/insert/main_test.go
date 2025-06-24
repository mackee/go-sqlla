package insert_test

import (
	"os"
	"testing"
	"time"

	utils "github.com/mackee/go-sqlla/examples/utils"
	insert "github.com/mackee/go-sqlla/v2/docs/examples/basic/insert"
)

func TestInsertUser(t *testing.T) {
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

	user := insert.User{
		Name:      "Alice",
		Email:     "alice@example.com",
		Age:       28,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	t.Run("Insert user with ToSql", func(t *testing.T) {
		insertQuery := insert.NewUserSQL().Insert().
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

		t.Logf("Generated SQL: %s", query)
		t.Logf("Arguments: %v", args)

		result, err := db.Exec(query, args...)
		if err != nil {
			t.Fatalf("Failed to insert user: %v", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			t.Fatalf("Failed to get last insert ID: %v", err)
		}

		if id <= 0 {
			t.Errorf("Expected positive ID, got %d", id)
		}
	})

	t.Run("Insert user with ExecContext", func(t *testing.T) {
		insertQuery := insert.NewUserSQL().Insert().
			ValueName("Bob").
			ValueEmail("bob@example.com").
			ValueAge(35).
			ValueIsActive(false).
			ValueCreatedAt(now).
			ValueUpdatedAt(now)

		// ExecContextで挿入し、返却されたUserを検証
		userInserted, err := insertQuery.ExecContext(t.Context(), db)
		if err != nil {
			t.Fatalf("Failed to insert user with ExecContext: %v", err)
		}
		if userInserted.ID <= 0 {
			t.Errorf("Expected positive ID, got %d", userInserted.ID)
		}
		if userInserted.Name != "Bob" {
			t.Errorf("Expected name 'Bob', got '%s'", userInserted.Name)
		}
		if userInserted.Email != "bob@example.com" {
			t.Errorf("Expected email 'bob@example.com', got '%s'", userInserted.Email)
		}
		if userInserted.Age != 35 {
			t.Errorf("Expected age 35, got %d", userInserted.Age)
		}
		if userInserted.IsActive != false {
			t.Errorf("Expected IsActive false, got %v", userInserted.IsActive)
		}
	})
}

func TestBulkInsertUsers(t *testing.T) {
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

	usersToInsert := []insert.User{
		{
			Name:      "Charlie",
			Email:     "charlie@example.com",
			Age:       22,
			IsActive:  true,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			Name:      "David",
			Email:     "david@example.com",
			Age:       40,
			IsActive:  false,
			CreatedAt: now,
			UpdatedAt: now,
		},
		{
			Name:      "Eve",
			Email:     "eve@example.com",
			Age:       31,
			IsActive:  true,
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	t.Run("Bulk insert users with ExecContext", func(t *testing.T) {
		bulkInsertQuery := insert.NewUserSQL().BulkInsert()
		for _, u := range usersToInsert {
			iq := insert.NewUserSQL().Insert().
				ValueName(u.Name).
				ValueEmail(u.Email).
				ValueAge(u.Age).
				ValueIsActive(u.IsActive).
				ValueCreatedAt(u.CreatedAt).
				ValueUpdatedAt(u.UpdatedAt)
			bulkInsertQuery.Append(iq)
		}

		// ExecContextでバルクインサートを実行
		// SQLiteドライバはBulkInsertのLastInsertIdを正しく返さないことがあるため、
		// 戻り値のID検証は行わず、影響を受けた行数で確認します。
		result, err := bulkInsertQuery.ExecContext(t.Context(), db)
		if err != nil {
			t.Fatalf("Failed to bulk insert users with ExecContext: %v", err)
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			t.Fatalf("Failed to get rows affected: %v", err)
		}
		if rowsAffected != int64(len(usersToInsert)) {
			t.Errorf("Expected %d rows affected, got %d", len(usersToInsert), rowsAffected)
		}

		// 実際に挿入されたかを確認 (例: COUNT)
		// Count() メソッドは存在しないため、SetColumns("COUNT(*)") を使用し、
		// QueryRowContextを直接呼び出して結果を取得する
		var count int64
		countQueryBuilder := insert.NewUserSQL().Select().SetColumns("COUNT(*)")
		countQuery, countArgs, err := countQueryBuilder.ToSql()
		if err != nil {
			t.Fatalf("Failed to build count SQL: %v", err)
		}
		row := db.QueryRowContext(t.Context(), countQuery, countArgs...)
		if err := row.Scan(&count); err != nil {
			t.Fatalf("Failed to count users: %v", err)
		}
		if count != int64(len(usersToInsert)) {
			t.Errorf("Expected count %d, got %d", len(usersToInsert), count)
		}

		// 挿入された内容の一部を確認 (例: 最初のユーザー)
		// WhereEmailではなくEmailメソッドを使用
		selectQuery := insert.NewUserSQL().Select().Email(usersToInsert[0].Email)
		fetchedUser, err := selectQuery.SingleContext(t.Context(), db)
		if err != nil {
			t.Fatalf("Failed to fetch inserted user: %v", err)
		}
		if fetchedUser.Name != usersToInsert[0].Name {
			t.Errorf("Expected name '%s', got '%s'", usersToInsert[0].Name, fetchedUser.Name)
		}
		if fetchedUser.Age != usersToInsert[0].Age {
			t.Errorf("Expected age %d, got %d", usersToInsert[0].Age, fetchedUser.Age)
		}
	})
}
