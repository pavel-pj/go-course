package main

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

// validator проверяет строку на соответствие некоторому условию
// и возвращает результат проверки
type validator func(s string) bool

// digits возвращает true, если s содержит хотя бы одну цифру
// согласно unicode.IsDigit(), иначе false
func digits(s string) bool {

	for _, v := range s {
		if unicode.IsDigit(v) {
			return true
		}
	}

	return false
}

// letters возвращает true, если s содержит хотя бы одну букву
// согласно unicode.IsLetter(), иначе false
func letters(s string) bool {
	for _, v := range s {
		if unicode.IsLetter(v) {
			return true
		}
	}
	return false
}

// minlen возвращает валидатор, который проверяет, что длина
// строки согласно utf8.RuneCountInString() не меньше указанной
func minlen(length int) validator {

	return func(s string) bool {

		if utf8.RuneCountInString(s) < length {
			return false
		}
		return true

	}
}

// and возвращает валидатор, который проверяет, что все
// переданные ему валидаторы вернули true
func and(funcs ...validator) validator {

	return func(s string) bool {
		for _, fn := range funcs {
			if !fn(s) {
				return false
			}
		}
		return true
	}
}

// or возвращает валидатор, который проверяет, что хотя бы один
// переданный ему валидатор вернул true
func or(funcs ...validator) validator {

	return func(s string) bool {
		for _, fn := range funcs {
			if fn(s) {
				return true
			}
		}
		return false
	}
}

func main() {

	r := or()("anything")

	fmt.Println(r)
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
