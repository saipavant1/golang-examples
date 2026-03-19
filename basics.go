package main

import (
	"fmt"
)

func main() {

	// Declare variable
	var str = "initial"

	// boolean
	var boolvalue bool = true

	// Shorthand to declare and initialize a variable
	str2 := "short"

	// declare multiple variables
	var b, c int = 1, 2

	// Declare constant variable

	const pi = 3.14

	fmt.Println("string ", str)
	fmt.Println("string 2 ", str2)
	fmt.Println("boolean value ", boolvalue)
	fmt.Println("multi values ", b, c)
	fmt.Println("constant value of pi", pi)
	// forloop()
	switchcase_basic()
	switchcase_multi_expression()
	switchcase_time()
}
