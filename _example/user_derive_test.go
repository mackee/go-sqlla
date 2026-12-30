package example_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	example "github.com/mackee/go-sqlla/_example"
)

// Queries derived from the same base must keep their own conditions. Three
// conditions leave spare capacity in the slice, which is when a plain append
// would write to the array of the base.
func TestDerivedQueriesDoNotShareState(t *testing.T) {
	type toSqler interface {
		ToSql() (string, []any, error)
	}
	check := func(t *testing.T, query toSqler, last string) {
		t.Helper()
		_, vs, err := query.ToSql()
		if err != nil {
			t.Fatal("unexpected error:", err)
		}
		if diff := cmp.Diff(last, vs[len(vs)-1]); diff != "" {
			t.Error("last value is not matched:", diff)
		}
	}

	t.Run("select", func(t *testing.T) {
		base := example.NewUserSQL().Select().ID(1).Name("a").Rate(3)
		x, y := base.Name("X"), base.Name("Y")
		check(t, x, "X")
		check(t, y, "Y")
	})
	t.Run("select or", func(t *testing.T) {
		base := example.NewUserSQL().Select().ID(1).Name("a").Rate(3)
		x := base.Or(example.NewUserSQL().Select().Name("X"))
		y := base.Or(example.NewUserSQL().Select().Name("Y"))
		check(t, x, "X")
		check(t, y, "Y")
	})
	t.Run("update", func(t *testing.T) {
		base := example.NewUserSQL().Update().SetRate(1).WhereID(1).WhereName("a").WhereRate(3)
		x, y := base.WhereName("X"), base.WhereName("Y")
		check(t, x, "X")
		check(t, y, "Y")
	})
	t.Run("delete", func(t *testing.T) {
		base := example.NewUserSQL().Delete().ID(1).Name("a").Rate(3)
		x, y := base.Name("X"), base.Name("Y")
		check(t, x, "X")
		check(t, y, "Y")
	})
	t.Run("join clause", func(t *testing.T) {
		base := example.NewUserSQL().Select().JoinClause("JOIN a").JoinClause("JOIN b").JoinClause("JOIN c")
		x, y := base.JoinClause("JOIN x"), base.JoinClause("JOIN y")
		xs, _, err := x.ToSql()
		if err != nil {
			t.Fatal("unexpected error:", err)
		}
		if diff := cmp.Diff("SELECT "+userAllColumns+" FROM `user` JOIN a JOIN b JOIN c JOIN x;", xs); diff != "" {
			t.Error("query is not matched:", diff)
		}
		ys, _, err := y.ToSql()
		if err != nil {
			t.Fatal("unexpected error:", err)
		}
		if diff := cmp.Diff("SELECT "+userAllColumns+" FROM `user` JOIN a JOIN b JOIN c JOIN y;", ys); diff != "" {
			t.Error("query is not matched:", diff)
		}
	})
}
