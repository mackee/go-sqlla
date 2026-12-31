package postgresql_test

import (
	"errors"
	"testing"

	"github.com/mackee/go-sqlla/_example/postgresql"
	"github.com/mackee/go-sqlla/v3"
)

func TestEmptyIn(t *testing.T) {
	for name, query := range map[string]interface {
		ToSql() (string, []any, error)
	}{
		"select": postgresql.NewAccountSQL().Select().IDIn(),
		"update": postgresql.NewAccountSQL().Update().SetName("hoge").WhereIDIn(),
		"delete": postgresql.NewAccountSQL().Delete().IDIn(),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := query.ToSql(); !errors.Is(err, sqlla.ErrEmptyIn) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
