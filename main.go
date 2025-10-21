package main

import (
	"fmt"
)

func calculate(a float64, b float64, op string) float64 {
	switch op {
	case "+":
		return a + b
	case "-":
		return a - b
	case "*":
		return a * b
	case "/":
		if b != 0 {
			return a / b
		}
		fmt.Println("Error: Division by zero!")
		return 0
	default:
		fmt.Println("Error: Unknown operator!")
		return 0
	}
}

func main() {
	var a, b float64
	var op string

	fmt.Println("Enter first number:")
	fmt.Scan(&a)
	fmt.Println("Enter operator (+, -, *, /):")
	fmt.Scan(&op)
	fmt.Println("Enter second number:")
	fmt.Scan(&b)

	result := calculate(a, b, op)
	fmt.Printf("Result: %.2f\n", result)
}
