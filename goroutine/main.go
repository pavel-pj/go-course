package main

import (
	"fmt"
	"strings"
)

func cat(s string, n int) string {

	l := map[string]int{}
	str := strings.Builder{}

	for _, v := range s {
		fmt.Println(string(v))
		key := string(v)

		if _, ok := l[key]; ok {
			l[key] = l[key] + 1
		} else {
			l[key] = 1
		}

		if l[key] <= n {
			str.WriteString(key)
		}

	}

	return str.String()
}

func main() {
	d := cat("ёжёжик", 1) //"awsdeb"
	fmt.Println(d)
}

/*
func workerAdd(in <-chan int64, sum *atomic.Int64) {
	var local int64

	for v := range in {
		local = local + v*4
	}

	sum.Add(int64(local) * 4)
}

func main() {
	start := time.Now()

	in := make(chan int64, 5200)

	var wg sync.WaitGroup
	var sum atomic.Int64

	for x := 0; x < 4424; x++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			workerAdd(in, &sum)
		}()
	}
	var x int64
	for x = 1; x < 100_000; x++ {
		in <- x
	}

	close(in)
	wg.Wait()

	fmt.Println("Результат:", sum.Load())
	fmt.Println("Время:", time.Since(start))
}
*/
