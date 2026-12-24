package main

func filterOdd(nums []int) []int {
	result := nums[:0]

	for _, v := range nums {
		if v%2 != 0 {
			result = append(result, v)
		}
	}

	return result
}

type User struct {
	Age int
}

func main() {

	var s []int

	for i := 0; i < 100_000; i++ {
		s = append(s, i)
	}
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
