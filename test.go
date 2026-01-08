package main

import (
	"fmt"
	"math/rand/v2" // Use v2 for modern Go applications
)

func main() {
	// Generate a random integer n, where 0 <= n < 100
	fmt.Print(rand.IntN(100), ",")
	fmt.Print(rand.IntN(100))
	fmt.Println()

	// Generate a random float64 f, where 0.0 <= f < 1.0
	fmt.Println(rand.Float64())

	// Generate a random float in a specific range, e.g., 5.0 <= f' < 10.0
	fmt.Print((rand.Float64()*5)+5, ",")
	fmt.Print((rand.Float64() * 5) + 5)
	fmt.Println()
}
