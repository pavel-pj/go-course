package main

import "fmt"

func main() {

	var num int
	fmt.Println("Введите число")
	if _, err := fmt.Scan(&num); err != nil {
		fmt.Printf("Значение должно быть числом")
		return
	}

	for x := 1; x <= num; x++ {

		switch {

		case (x%3 == 0) && (x%5 == 0):
			fmt.Printf("%d, FizzBuzz\n", x)
		case x%3 == 0:
			fmt.Printf("%d, Fizz\n", x)
		case x%5 == 0:
			fmt.Printf("%d, Buzz\n", x)
		default:
			fmt.Printf("%d\n", x)

		}
	}

}
