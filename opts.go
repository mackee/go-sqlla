package sqlla

import (
	"strconv"
	"strings"
)

const (
	Asc  OrderSimple = "ASC"
	Desc OrderSimple = "DESC"
)

type Order interface {
	WithColumn(columnName string) OrderWithColumn
}

type OrderWithColumn interface {
	OrderExpr() string
	OrderExprPg(offset int) (string, int)
	Values() []any
}

// Orders is a list of ORDER BY terms. Earlier terms take precedence.
type Orders []OrderWithColumn

// Append returns a new list with order added as the last term. The receiver is
// left untouched, so queries derived from the same base do not affect each other.
func (o Orders) Append(order OrderWithColumn) Orders {
	orders := make(Orders, len(o), len(o)+1)
	copy(orders, o)
	return append(orders, order)
}

// OrderExpr returns the comma separated terms with placeholders for MySQL/SQLite.
func (o Orders) OrderExpr() string {
	exprs := make([]string, 0, len(o))
	for _, order := range o {
		exprs = append(exprs, order.OrderExpr())
	}
	return strings.Join(exprs, ", ")
}

// OrderExprPg returns the comma separated terms with numbered placeholders for PostgreSQL.
func (o Orders) OrderExprPg(offset int) (string, int) {
	exprs := make([]string, 0, len(o))
	for _, order := range o {
		var expr string
		expr, offset = order.OrderExprPg(offset)
		exprs = append(exprs, expr)
	}
	return strings.Join(exprs, ", "), offset
}

// Values returns the placeholder values of all terms in order.
func (o Orders) Values() []any {
	var vs []any
	for _, order := range o {
		vs = append(vs, order.Values()...)
	}
	return vs
}

type OrderSimple string

type orderSimpleWithColumn struct {
	order      OrderSimple
	columnName string
}

func (o OrderSimple) WithColumn(columnName string) OrderWithColumn {
	return &orderSimpleWithColumn{order: o, columnName: columnName}
}

func (o *orderSimpleWithColumn) OrderExpr() string {
	return o.columnName + " " + string(o.order)
}

func (o *orderSimpleWithColumn) OrderExprPg(offset int) (string, int) {
	return o.columnName + " " + string(o.order), offset
}

func (o *orderSimpleWithColumn) Values() []any {
	return nil
}

type OrderWithOperator struct {
	op    OperatorBinary
	value any
	order OrderSimple
}

func NewOrderWithOperator(op OperatorBinary, value any, order OrderSimple) *OrderWithOperator {
	return &OrderWithOperator{op: op, value: value, order: order}
}

func (o *OrderWithOperator) WithColumn(columnName string) OrderWithColumn {
	return &orderWithOperatorAndColumn{owo: o, columnName: columnName}
}

type orderWithOperatorAndColumn struct {
	owo        *OrderWithOperator
	columnName string
}

func (o *orderWithOperatorAndColumn) OrderExpr() string {
	return o.columnName + " " + string(o.owo.op) + " ? " + string(o.owo.order)
}

func (o *orderWithOperatorAndColumn) OrderExprPg(offset int) (string, int) {
	return o.columnName + " " + string(o.owo.op) + " $" + strconv.Itoa(offset+1) + " " + string(o.owo.order), offset + 1
}

func (o *orderWithOperatorAndColumn) Values() []any {
	return []any{o.owo.value}
}
