package value

import "fmt"

type Value interface {
	Value() string
}

type typ interface {
	IsType()
}

// Numeric is the set of Go types a CSS number or length can be built from.
type Numeric interface {
	int | float32 | float64 | string
}

// NumberValue is a plain CSS number.
type NumberValue[T Numeric] struct {
	value T
}

func (n *NumberValue[T]) Value() string {
	return fmt.Sprintf("%#v", n.value)
}

type LiteralValue struct {
	value string
}

func (l *LiteralValue) Value() string {
	return l.value
}

func Number[T Numeric](val T) *NumberValue[T] {
	return &NumberValue[T]{value: val}
}

func Literal(v string) *LiteralValue {
	return &LiteralValue{value: v}
}

type CustomProperty struct {
	name string
}

func (p *CustomProperty) Value() string {
	return fmt.Sprintf("var(--%s)", p.name)
}

func Property(name string) *CustomProperty {
	return &CustomProperty{name: name}
}
