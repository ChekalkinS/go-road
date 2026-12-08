package main

import (
	"fmt"
)

func main() {
	var integer int
	var integer_64 int64
	var real float64
	var boolean bool
	var text string

	fmt.Printf("%T = %#v\n", integer, integer)
	fmt.Printf("%T = %#v\n", integer_64, integer_64)
	fmt.Printf("%T = %#v\n", real, real)
	fmt.Printf("%T = %#v\n", boolean, boolean)
	fmt.Printf("%T = %#v\n", text, text)

	// Явное приведение типов
	var a int32 = 42
	b := int64(a)

	fmt.Printf("Var b has type: %T and value: %v\n", b, b)

	// Переполнение типов
	var x int32 = 2_147_483_640
	var y int32 = 10

	fmt.Printf("Type int32 overflow: %d\n", x+y)

	var z int64 = 9_223_372_036_854_775_800
	var w int64 = 10

	fmt.Printf("Type int64 overflow: %d\n", z+w)
}
