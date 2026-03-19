package main

import (
	"fmt"
)

func forloop() {

	// For loop initilization, condition and post statement
	// A classic initial/condition/after for loop.
	for j := 0; j < 5; j++ {
		fmt.Println("forloop", j)

	}

	// For loop with range
	// Another way of accomplishing the basic “do this N times” iteration is range over an integer.
	for t := range 5 {
		fmt.Println("for loop t:= range", t)
	}

	// Only For loop
	//for without a condition will loop repeatedly until you
	// break out of the loop or return from the enclosing function.

	for {
		fmt.Println("Only for loop in the range")
		break
	}

	// for loop with condition
	// You can also continue to the next iteration of the loop.

	for i := range 10 {
		if i%2 == 0 {
			fmt.Println("Even number", i)
		} else {
			fmt.Println("Odd number", i)
		}
	}

}
