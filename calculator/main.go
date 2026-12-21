package main

import "fmt"

func main() {
	var num1, num2, result float64
	var operation string

	num1, err = readNumber("Введите первое число")
	if err != nil {
		fmt.Printf()
	}
	num2, err = readNumber("Введите второе число")
	fmt.Println("Введите операцию: +-*/")
	fmt.Scan(&operation)

	switch operation {
	case "+":
		result = add(num1, num2)
	case "-":
		result = subtract(num1, num2)
	case "*":
		result = multiply(num1, num2)
	case "/":
		result, _ = divide(num1, num2)
	}

	fmt.Printf("Результат:%v\n", result)
}

func add(a, b float64) float64 {

	return a + b
}

func subtract(a, b float64) float64 {

	return a - b
}

func multiply(a, b float64) float64 {

	return a * b
}

func divide(a, b float64) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func readNumber(prompt string) (float64, error) {
	var num float64
	fmt.Println(prompt)

	if _, err := fmt.Scan(&num); err != nil {
		 
		return 0, fmt.Printf(err
	}

	return num, nil
}
