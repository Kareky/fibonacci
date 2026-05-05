package fibonacci

import "fmt"

var memo = make(map[int]int)

// function to calculate the nth Fibonacci number
// if the input is negative, it returns -1 to indicate an error
func Fibonacci(n int) int {
	if n < 0 {
		return -1 // Return -1 for negative input
	}

	if n == 0 || n == 1 {
		return n
	}

	if val, exists := memo[n]; exists {
		return val
	}

	memo[n] = Fibonacci(n-1) + Fibonacci(n-2)
	return memo[n]
}

// helper function to print the Fibonacci number for testing purposes
func PrintFibonacci(n int) string {
	result := Fibonacci(n)
	if result != -1 {
		return fmt.Sprintf("Fibonacci of %d is %d", n, result)
	}
	return "Fibonacci is not defined for negative numbers."
}