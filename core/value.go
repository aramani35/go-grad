package core

import "fmt"

// Generic set for keeping track of children
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(elem T) { // map var is already a pointer under the hood
	s[elem] = struct{}{}
}

type Value struct {
	Data     float32
	Grad     float32
	Label    string
	Op       string
	Children Set[*Value]
}

type ValueOpt func(*Value)

func WithLabel(label string) ValueOpt {
	return func(v *Value) {
		v.Label = label
	}
}

func WithOp(op string) ValueOpt {
	return func(v *Value) {
		v.Op = op
	}
}

func WithChildren(children []*Value) ValueOpt {
	return func(v *Value) {
		for _, child := range children {
			v.Children.Add(child)
		}
	}
}

func NewValue(data float32, opts ...ValueOpt) *Value {
	val := &Value{
		Data:     data,
		Grad:     0.0,
		Label:    "",
		Op:       "",
		Children: make(Set[*Value]),
	}

	for _, opt := range opts {
		opt(val)
	}

	return val
}

func (v Value) String() string {
	return fmt.Sprintf("Value(Label: %q, Data: %.5f, Grad: %.5f)", v.Label, v.Data, v.Grad)
}
