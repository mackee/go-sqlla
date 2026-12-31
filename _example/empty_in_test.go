package example_test

import (
	"errors"
	"testing"

	example "github.com/mackee/go-sqlla/_example"
	"github.com/mackee/go-sqlla/v3"
)

func TestEmptyIn(t *testing.T) {
	var ids []example.UserId
	for name, query := range map[string]interface {
		ToSql() (string, []any, error)
	}{
		"select": example.NewUserSQL().Select().IDIn(ids...),
		"update": example.NewUserSQL().Update().SetName("hoge").WhereIDIn(ids...),
		"delete": example.NewUserSQL().Delete().IDIn(ids...),
		"or": example.NewUserSQL().Select().Or(
			example.NewUserSQL().Select().Name("hoge"),
			example.NewUserSQL().Select().IDIn(ids...),
		),
		"nullable": example.NewGroupSQL().Select().SubLeaderUserIDIn(),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := query.ToSql(); !errors.Is(err, sqlla.ErrEmptyIn) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
