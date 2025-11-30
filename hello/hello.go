package main

import "fmt"

func main() {

	const BASE_NUM = 7000

	var x int = 5
	var y float32 = 3.6
	var isHtmlPL bool = false 

	isGoPL := true

	myName := "Hobaydi"
	myTitle := `
	Fullstack Developer
	& Golang Developer
	`

	fmt.Println(myName, myTitle)

	fmt.Println(isGoPL, BASE_NUM)
	fmt.Println(x, y, isHtmlPL)
}