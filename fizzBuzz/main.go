package main

import "fmt"

type Season int8

const (
	A Season = iota + 1
	B
	C
	D
)

func (s Season) String() string {
	// по значению s верни название сезона
	switch s {
	case A:
		return "Winter"
	case B:
		return "Spring"
	case C:
		return "Summer"
	case D:
		return "Autumn"
	default:
		return "NO value"
	}
}
func main() {
	var Spring Season
	Spring = 1
	fmt.Println(int(Spring)) // 1
	fmt.Println(Spring)      // "весна"

}
