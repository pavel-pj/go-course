package stats

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// CountLines считает количество строк в тексте.
func CountLines(text string) int {
	counter := 1

	for _, r := range text {

		if r == '\n' {
			counter++
		}
	}

	return counter
}

// CountWords считает количество слов в тексте.
func CountWords(text string) int {
	counter := 1

	for _, r := range text {

		if r == ' ' || r == '\n' {

			counter++
		}
	}

	return counter
}

// CountChars считает количество символов (рун) в тексте.
func CountChars(text string) int {
	var counter int
	for i, _ := range text {
		_ = i

		counter++
	}
	return counter
}

// WordFrequency возвращает карту слово→количество.
// Все слова приведены к нижнему регистру.
func WordFrequency(text string) map[string]int {

	words := map[string]int{}

	iter := 0
	for i, r := range text {

		if r == ' ' || r == '\n' {
			key := text[iter:i]
			fmt.Println(key)
			iter = i + 1
			if _, ok := words[strings.ToLower(key)]; !ok {
				words[strings.ToLower(key)] = 1
			} else {
				words[strings.ToLower(key)] = words[strings.ToLower(key)] + 1
			}

		}
	}
	return words
}

// TopWords возвращает топ-N слов по частоте.
// Результат — слайс пар (слово, количество), отсортированный по убыванию.
func TopWords(freq map[string]int, n int) []WordCount {

	data := []WordCount{}
	for k, v := range freq {
		data = append(data, WordCount{
			Word:  k,
			Count: v,
		})
	}

	slices.SortFunc(data, func(a, b WordCount) int {
		return cmp.Compare(b.Count, a.Count)
	})

	return data[:n]

}

// WordCount — пара слово + количество для сортировки.
type WordCount struct {
	Word  string
	Count int
}
