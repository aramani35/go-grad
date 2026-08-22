package core

func (s *Value) Add(o *Value, labelstr ...string) *Value {
	label := ""
	if len(labelstr) > 0 {
		label = labelstr[0]
	}
	return NewValue(
		s.Data+o.Data,
		WithLabel(label),
		WithOp("+"),
		WithChildren([]*Value{s, o}),
	)
}

func (s *Value) Mul(o *Value, labelstr ...string) *Value {
	label := ""
	if len(labelstr) > 0 {
		label = labelstr[0]
	}

	return NewValue(
		s.Data*o.Data,
		WithLabel(label),
		WithOp("*"),
		WithChildren([]*Value{s, o}),
	)
}
