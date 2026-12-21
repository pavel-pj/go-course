package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {

	var name string
	var age int8
	var height float32

	fmt.Printf("name:%s, age:%d, height:%.1f\n", name, age, height)
	fmt.Printf("Ваше имя?\n")
	fmt.Scan(&name)

	fmt.Printf("Ваш возраст?\n")
	if _, err := fmt.Scan(&age); err != nil {
		fmt.Printf("Ошибка ввода возраста: %v\n", err)
		return
	}

	fmt.Printf("Ваш рост\n")
	var input string
	if _, err := fmt.Scanln(&input); err != nil {
		fmt.Printf("Ошибка чтения роста: %v\n", err)
		return
	}

	value, err := strconv.ParseFloat(input, 32)
	if err != nil {
		fmt.Println("Введите рост числом, например 175.5.")
		return
	}
	height = float32(value)
	fmt.Println(predictor(age))
}

func predictor(age int8) string {
	year := time.Now().Year()
	birth := year - int(age)

	futureAge := age + int8(10)
	return fmt.Sprintf("Через 10 лет тебе будет %d\nГод рождения: %d", futureAge, birth)

}
