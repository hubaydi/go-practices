package main

import "fmt"

type Employee struct {
	ID   int
	Name string
	Age  int
	Salary float64
}

func employeeDetails(data Employee) Employee {
	
	employee := Employee{
		ID:     data.ID,
		Name:   data.Name,
		Age:    data.Age,
		Salary: data.Salary,
	}

	fmt.Println("Employee Details:")
	fmt.Println("ID:", employee.ID)
	fmt.Println("Name:", employee.Name)
	fmt.Println("Age:", employee.Age)
	fmt.Printf("Salary: %.2f\n", employee.Salary)
	return employee
}

func main() {

	// panic example
	emp1 := employeeDetails(Employee{ID: 101, Name: "Geedi", Age: 30, Salary: 50000.0})

	if emp1.Age < 18 {
		panic("Employee age is below the legal working age!")
	} else {
		fmt.Println("\nEmployee is of legal working age.")
	}

}