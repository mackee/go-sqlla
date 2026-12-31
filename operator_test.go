package sqlla_test

import (
	"testing"

	"github.com/mackee/go-sqlla/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInOperator(t *testing.T) {
	op := sqlla.MakeInOperator(3)
	assert.Equal(t, "IN(?,?,?)", op.String())

	q, err := op.ToSql()
	require.NoError(t, err)
	assert.Equal(t, "IN(?,?,?)", q)

	q, offset, err := op.ToSqlPg(2)
	require.NoError(t, err)
	assert.Equal(t, "IN($3,$4,$5)", q)
	assert.Equal(t, 5, offset)
}

func TestInOperatorWithoutValues(t *testing.T) {
	for _, n := range []int{0, -1} {
		op := sqlla.MakeInOperator(n)
		assert.Equal(t, "IN()", op.String())

		_, err := op.ToSql()
		assert.ErrorIs(t, err, sqlla.ErrEmptyIn)

		_, _, err = op.ToSqlPg(0)
		assert.ErrorIs(t, err, sqlla.ErrEmptyIn)
	}
}

func TestExprMultiValueWithoutValues(t *testing.T) {
	expr := sqlla.ExprMultiValue[int64]{Column: "`id`", Op: sqlla.MakeInOperator(0)}

	_, _, err := expr.ToSql()
	assert.ErrorIs(t, err, sqlla.ErrEmptyIn)
	assert.ErrorContains(t, err, "`id`")

	_, _, _, err = expr.ToSqlPg(0)
	assert.ErrorIs(t, err, sqlla.ErrEmptyIn)
	assert.ErrorContains(t, err, "`id`")
}
