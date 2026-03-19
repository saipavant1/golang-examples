package main

import (
	"fmt"
	"math"
	"time"
)

const s string = "constant11"

func nandi() {
	fmt.Println("Starting server on port 8080...")
	const n = 500000000
	age := "20"
	fmt.Printf("My age is %s\n", age)
	fmt.Printf("%T, %s", s, s)
	fmt.Println(math.Sin(30), "\n")
	star()
}
func star() {

	fmt.Printf("Hello, %d", s)
	t := time.Now().YearDay()
	fmt.Println("\n", t)
}
