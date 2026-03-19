package main

import (
	"fmt"
	"time"
)

func switchcase_basic() {
	newvalue := 100
	fmt.Println("%T", newvalue)

	// Here’s a basic switch.

	i := 1
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	default:
		fmt.Println("other")
	}

}

// You can use commas to separate multiple expressions in the same case statement.
// We use the optional default case in this example as well.

func switchcase_multi_expression() {

	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It is weekend")
	default:
		fmt.Println("Weekeday")
	}

}

func switchcase_time() {
	t := time.Now()

	switch {
	case t.Hour() < 12:
		fmt.Println("Good morning!")
	default:
		fmt.Println("Good afternoon.")
	}
}
