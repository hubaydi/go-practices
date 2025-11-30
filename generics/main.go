package main

import "fmt"

func PrintType[T any](value T) {
	fmt.Printf("Type: %T, Value: %v\n", value, value)
}

// basic func that returns two values of any type
func ReturnTwoValues[T any](a, b T) (T, T) {
	return a, b
}

func main() {
	PrintType(42)
	PrintType("Hello, Generics!")
	PrintType(3.14)
	PrintType([]int{1, 2, 3})

	a, b := ReturnTwoValues(10, 20)
	fmt.Printf("\nReturned values: %v, %v\n", a, b)

	x, y := ReturnTwoValues("foo", "bar")
	fmt.Printf("Returned values: %v, %v\n", x, y)

	f1, f2 := ReturnTwoValues(1.5, 2.5)
	fmt.Printf("Returned values: %v, %v\n", f1, f2)

	arr1, arr2 := ReturnTwoValues([]string{"a", "b"}, []string{"c", "d"})
	fmt.Printf("Returned values: %v, %v\n", arr1, arr2)
}