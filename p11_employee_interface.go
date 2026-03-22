package main

import "fmt"

// Interface
type Employee interface {
	calculateSalary() float64
}

// Regular Employee structure
type RegularEmployee struct {
	name   string
	salary float64
}

// Part-Time Employee structure
type PartTimeEmployee struct {
	name  string
	hours float64
	rate  float64
}

// Method for Regular Employee
func (r RegularEmployee) calculateSalary() float64 {
	return r.salary
}

// Method for Part-Time Employee
func (p PartTimeEmployee) calculateSalary() float64 {
	return p.hours * p.rate
}

func main() {

	// Create employees
	e1 := RegularEmployee{"Shivam", 30000}
	e2 := PartTimeEmployee{"Rahul", 5, 200} // 5 hours × 200

	// Store in interface slice
	employees := []Employee{e1, e2}

	// Calculate and display salary
	for i := 0; i < len(employees); i++ {
		fmt.Println("Salary of employee", i+1, "=", employees[i].calculateSalary())
	}
}
