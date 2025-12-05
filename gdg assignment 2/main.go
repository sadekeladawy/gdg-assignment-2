package main

import (
	"gdg assignment 2/mymath"
	"fmt"
)

func main() {
	var num1, num2 float64
	var op string
	var result float64
	fmt.Print("Enter first number: ")
	fmt.Scanln(&num1)

	fmt.Print("Enter second number: ")
	fmt.Scanln(&num2)

	fmt.Print("Enter operation (+, -, *, /): ")
	fmt.Scanln(&op)

	if op == "+" {
		result = mymath.Add(num1, num2)
	} else if op == "-" {
		result = mymath.Subtract(num1, num2)
	} else if op == "*" {
		result = mymath.Multiply(num1, num2)
	} else if op == "/" {
		if num2 == 0 {
			fmt.Println("Error: Cannot divide by zero")
			return
		}
		result = mymath.Division(num1, num2)
	} else {
		fmt.Println("Invalid operation")
		return
	}

	fmt.Println("Result:", result)

}

