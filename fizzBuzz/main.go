package main

import (
	"cmp"
	"fmt"
	"slices"
)

// Slot описывает полуоткрытый интервал времени [Start, End) в минутах.
type Slot struct {
	Start int
	End   int
}

func MergeBusy(slots []Slot) []Slot {

	if len(slots) == 0 {
		return []Slot{}
	}

	sorted := make([]Slot, len(slots))
	var res []Slot
	copy(sorted, slots)

	slices.SortFunc(sorted, func(a, b Slot) int {
		return cmp.Compare(a.Start, b.Start)
	})

	// Записываем первый элемент.
	res = append(res, sorted[0])

	//fmt.Println("sorted", sorted)
	for i := 1; i < len(slots); i++ {
		lastSlot := res[len(res)-1]
		newSlot := sorted[i]

		//fmt.Println("Текущий res: ", res)
		//fmt.Printf("Проверка a{%d,%d} b{%d,%d}\n", lastSlot.Start, lastSlot.End, newSlot.Start, newSlot.End)
		if lastSlot.End >= newSlot.Start && newSlot.End > lastSlot.End {
			//1. линейный порядок - b после a : МЕРДЖИМ a + b
			//fmt.Printf("ВНУТРИ ПРОВЕРКИ 1\n")
			//res = append(res, Slot{Start: sorted[i].Start, End: sorted[i+1].Start})
			res[len(res)-1] = Slot{Start: lastSlot.Start, End: newSlot.End}
		} else if lastSlot.Start <= newSlot.Start && lastSlot.End >= newSlot.Start {
			//2. линейный порядок - b ВНУТРИ a : МЕРДЖИМ a + b
			//fmt.Printf("ВНУТРИ ПРОВЕРКИ 2\n")
			res[len(res)-1] = Slot{Start: lastSlot.Start, End: lastSlot.End}
		} else {
			res = append(res, Slot{Start: newSlot.Start, End: newSlot.End})
		}

		//fmt.Println("_____")

	}
	return res
}

func main() {

	m := []Slot{{9, 12}, {9, 15}, {10, 12}}

	dst := MergeBusy(m)

	fmt.Println("RESULT:", dst)

}
