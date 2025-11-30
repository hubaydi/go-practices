package main

import "fmt"

func main() {
	var a int = 58
	var b *int = &a // b is a pointer to an integer, storing the address of a

	fmt.Println("Value of a:", a)				 // Output: Value of a: 58
	fmt.Println("Address of a:", &a)      // Output: Address of a: 0xc0000140b0 (example)
	
	fmt.Println("Value of b (address of a):", b) // Output: Value of b (address of a): 0xc0000140b0 (example)
	fmt.Println("Value pointed to by b:", *b)    // Output: Value pointed to by b: 58
}