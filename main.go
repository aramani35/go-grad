package main

import (
	"fmt"

	"github.com/aramani35/go-grad/core"
	"github.com/aramani35/go-grad/viz"
)

func main() {
	a := core.NewValue(3.0, core.WithLabel("a"))
	b := core.NewValue(2.0, core.WithLabel("b"))
	c := a.Add(b, "c")
	d := c.Mul(a, "d")

	fmt.Println(c)
	fmt.Println(d)

	viz.CreateExprGraph(d)
}
