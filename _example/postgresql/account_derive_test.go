package postgresql_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/mackee/go-sqlla/_example/postgresql"
)

func TestDerivedUpsertsDoNotShareState(t *testing.T) {
	type toSqler interface {
		ToSql() (string, []any, error)
	}
	check := func(t *testing.T, query toSqler, expected string) {
		t.Helper()
		_, vs, err := query.ToSql()
		if err != nil {
			t.Fatal("unexpected error:", err)
		}
		if diff := cmp.Diff(expected, vs[len(vs)-1]); diff != "" {
			t.Error("last value is not matched:", diff)
		}
	}
	t.Run("insert", func(t *testing.T) {
		base := postgresql.NewAccountSQL().Insert().ValueName("a").OnConflictDoUpdate("id").ValueOnUpdateName("a")
		x, y := base.ValueOnUpdateName("X"), base.ValueOnUpdateName("Y")
		check(t, x, "X")
		check(t, y, "Y")
		check(t, base, "a")
	})
	t.Run("bulk insert", func(t *testing.T) {
		bulk := postgresql.NewAccountSQL().BulkInsert()
		bulk.Append(postgresql.NewAccountSQL().Insert().ValueName("a"))
		base := bulk.OnConflictDoUpdate("id").ValueOnUpdateName("a")
		x, y := base.ValueOnUpdateName("X"), base.ValueOnUpdateName("Y")
		check(t, x, "X")
		check(t, y, "Y")
		check(t, base, "a")
	})
}
