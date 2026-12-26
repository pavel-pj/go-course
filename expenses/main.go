package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Expenses struct {
	Name  string
	Value float64
}

func main() {

	src := flag.String("src", "", "/path/file.txt")
	dst := flag.String("dst", "", "/path/file2.txt")
	flag.Parse()

	if *src == "" {
		log.Fatalf("src parametr is mandatory")
		return
	}

	if *dst == "" {
		log.Fatalf("dst parametr is mandatory")
		return
	}

	file, err := os.Open(*src)
	if err != nil {
		log.Fatalf("could not open file: %s", *src)
		return
	}
	defer file.Close()

	err = os.Remove(*dst)
	if err != nil {
		log.Fatalf("Не удается удалить файл: %v", *dst)
	}

	out, err := os.OpenFile(*dst, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("could not open file: %s", *dst)
		return
	}

	defer out.Close()

	expenses, err := Parse(file)
	if err != nil {
		log.Fatal(err)
		return
	}

	report := Report(expenses)

	fmt.Println(expenses)
	fmt.Println(report)

}

func Parse(file *os.File) ([]Expenses, error) {

	scanner := bufio.NewScanner(file)
	var expenses []Expenses

	for scanner.Scan() {

		line := scanner.Text()
		data := strings.Split(line, ";")

		val, err := strconv.ParseFloat(strings.Trim(data[1], " "), 64)
		if err != nil {
			return nil, err
		}

		expenses = append(expenses, Expenses{
			Name:  strings.Trim(data[0], " "),
			Value: val,
		})

	}

	return expenses, nil
}

func Report(expenses []Expenses) string {

	var total float64
	var count int
	var average float64
	catM := make(map[string]float64)

	for _, e := range expenses {
		total = total + e.Value
		count++

		if val, ok := catM[e.Name]; ok {
			catM[e.Name] = val + e.Value

		} else {
			catM[e.Name] = e.Value

			//fmt.Println(catM)

		}

	}

	cat := make([]Expenses, len(catM))
	var i uint16
	for k, v := range catM {
		fmt.Printf("VAL:::%v", v)
		cat[i] = Expenses{
			Name:  k,
			Value: v,
		}
		//fmt.Println(cat[i])
		i++
	}

	slices.SortFunc(cat, func(a, b Expenses) int {
		return cmp.Compare(b.Value, a.Value)
	})
	average = total / float64(count)

	r := strings.Builder{}

	r.WriteString("=== Отчёт по расходам ===\n")
	r.WriteString("Всего трат: ")
	r.WriteString(strconv.Itoa(count))
	r.WriteString("\n")
	r.WriteString("Общая сумма: ")
	r.WriteString(strconv.FormatFloat(total, 'f', 2, 64))
	r.WriteString("\n")
	r.WriteString("Средний чек: ")
	r.WriteString(strconv.FormatFloat(average, 'f', 2, 64))
	r.WriteString("\n\nПо категориям:\n")

	for i, c := range cat {
		r.WriteString(strconv.Itoa(i + 1))
		r.WriteString(". ")
		r.WriteString(c.Name)
		r.WriteString(":")
		r.WriteString(strconv.FormatFloat(c.Value, 'f', 2, 64))
		r.WriteString("\n")
	}

	return r.String()
}

/*
func main() {

	in := flag.String("src", "", "/folder/path/file.txt")
	flag.Parse()

	if *in == "" {
		log.Fatalf("Параметр src обязателен!")
	}

	file, err := os.Open(*in)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}

	fmt.Println(*in)

}
*/
