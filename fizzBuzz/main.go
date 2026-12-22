package main

import (
	"fmt"
	"simd/archsimd"
	"time"
)

func main() {
	start := time.Now()

	a := []uint8{1, 2, 3, 4, 5, 6, 7, 8,
		9, 10, 11, 12, 13, 14, 15, 16}

	b := []uint8{10, 10, 10, 10, 10, 10, 10, 10,
		10, 10, 10, 10, 10, 10, 10, 10}

	x := archsimd.LoadUint8x16(a)
	y := archsimd.LoadUint8x16(b)

	result := x.Add(y)
	result.Store(a)

	//for x := 0; x < len(a); x++ {
	//	a[x] = a[x] + b[x]
	//}

	elapsed := time.Since(start)

	fmt.Println(a)
	fmt.Println("Время выполнения:", elapsed)
}
