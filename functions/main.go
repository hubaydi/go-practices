package main

import "fmt"

func greet(name string) {
	fmt.Println("Hello,", name)
}

func add(a int, b int) int {
	return a + b
}
func restParameters(numbers ...int) int {
	var sum int = 0
	for _, num := range numbers {
		sum += num
	}
	return sum
}

func main() {
	greet("Alice")
	result := add(10, 20)
	fmt.Println("Sum:", result)

	total := restParameters(1, 2, 3, 4, 5)
	fmt.Println("Total Sum:", total)


	// Function Expression
	multiply := func(x int, y int) int {
		return x * y
	}
	product := multiply(5, 6)
	fmt.Println("Product:", product)

	// Immediately Invoked Function Expression (IIFE), 
	// Also known as Self-Executing Anonymous Function
	func() {
		fmt.Println("This is an IIFE")
	}()
}