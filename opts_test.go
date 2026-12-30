package sqlla_test

import (
	"testing"

	"github.com/mackee/go-sqlla/v3"
	"github.com/stretchr/testify/assert"
)

func TestOrders(t *testing.T) {
	distance := sqlla.NewOrderWithOperator(sqlla.OpPgvectorL2, "v1", sqlla.Asc)
	orders := sqlla.Orders{}.
		Append(distance.WithColumn("embedding")).
		Append(sqlla.Desc.WithColumn("name")).
		Append(sqlla.NewOrderWithOperator(sqlla.OpPgvectorCosine, "v2", sqlla.Desc).WithColumn("embedding"))

	assert.Equal(t, "embedding <-> ? ASC, name DESC, embedding <=> ? DESC", orders.OrderExpr())

	expr, offset := orders.OrderExprPg(3)
	assert.Equal(t, "embedding <-> $4 ASC, name DESC, embedding <=> $5 DESC", expr)
	assert.Equal(t, 5, offset)

	assert.Equal(t, []any{"v1", "v2"}, orders.Values())
}

func TestOrdersAppendDoesNotShareState(t *testing.T) {
	base := sqlla.Orders{}
	for _, column := range []string{"a", "b", "c"} {
		base = base.Append(sqlla.Asc.WithColumn(column))
	}
	x := base.Append(sqlla.Asc.WithColumn("x"))
	y := base.Append(sqlla.Asc.WithColumn("y"))

	assert.Equal(t, "a ASC, b ASC, c ASC", base.OrderExpr())
	assert.Equal(t, "a ASC, b ASC, c ASC, x ASC", x.OrderExpr())
	assert.Equal(t, "a ASC, b ASC, c ASC, y ASC", y.OrderExpr())
}
