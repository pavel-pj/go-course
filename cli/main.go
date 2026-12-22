package main

import (
	"bufio"
	"cli/stats"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {

	src := flag.String("src", "path", "Путь до папки ")
	flag.Parse()

	file, err := os.Open(*src)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	text, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		//line := scanner.Text()
		//fmt.Println(line)
	}

	lines := stats.CountLines(string(text))
	//fmt.Printf("Всего строк: %d\n", lines)

	words := stats.CountWords(string(text))
	//fmt.Printf("Всего слов: %d\n", words)

	symbols := stats.CountChars(string(text))
	//fmt.Printf("Всего символов: %d\n", symbols)

	stat := stats.WordFrequency(string(text))
	//fmt.Println(stat)

	sorted := stats.TopWords(stat, 10)
	//fmt.Println(sorted)

	fmt.Printf("Строк:             %d\nСлов:              %d\nСимволов:          %d\nУникальных слов:   %d\n", lines, words, symbols, len(stat))
	fmt.Printf("Топ-10 слов:\n")
	for i, v := range sorted {
		fmt.Printf("%d. %s      -%d\n", i+1, v.Word, v.Count)
	}

}
