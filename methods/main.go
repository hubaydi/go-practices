package main

import "fmt"

type Person struct {
	name string
	age  int
}

func (p Person) greet() {
	fmt.Println("Hello, Your name is", p.name)
}

func (p *Person) haveBirthday() {
	p.age++
	fmt.Println("Happy Birthday", p.name, "you are now", p.age, "years old!")
}

func main() {
	person := Person {
		name: "Geeddi",
		age: 30,
	}
	person.greet()

	person.haveBirthday()
}