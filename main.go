package main

import (
	"github.com/Kareky/fibonacci/fibonacci"
)

func main() {
	n := 10
	fibonacci.PrintFibonacci(n)

	// Testing with a negative number
	n = -5
	fibonacci.PrintFibonacci(n)
}