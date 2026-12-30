package example_test

import (
	"context"
	"testing"
	"time"

	example "github.com/mackee/go-sqlla/_example"
)

func TestPlugin__UserExternal__Table__CreateMulti(t *testing.T) {
	ctx := context.Background()
	db := setupDB(t)

	table := example.NewUserExternalTable()
	now := time.Now()
	input := func(id uint64) example.UserExternalTableCreateInput {
		return example.UserExternalTableCreateInput{
			Id:        id,
			UserId:    id,
			CreatedAt: now,
			UpdatedAt: now,
		}
	}

	// A row whose primary key is the zero value must not be mixed into the
	// rows returned by the following CreateMulti.
	if _, err := table.Create(ctx, db, input(0)); err != nil {
		t.Fatal("cannot create row error:", err)
	}

	rows, err := table.CreateMulti(ctx, db, []example.UserExternalTableCreateInput{input(10), input(20)})
	if err != nil {
		t.Fatal("cannot create rows error:", err)
	}
	got := make(map[uint64]bool, len(rows))
	for _, row := range rows {
		got[row.Id] = true
	}
	if len(rows) != 2 || !got[10] || !got[20] {
		t.Errorf("unexpected created rows: len=%d ids=%v", len(rows), got)
	}
}
