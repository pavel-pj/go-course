package main

import "fmt"

type StockItem struct {
	SKU   string
	Units int
}

// Сканер прислал остатки с нескольких палет. Исправь Receive. Отрицательные количества замени нулями прямо во входном слайсе. Верни по каждому SKU одну карточку с суммой исправленных количеств.
func Receive(rows []StockItem) map[string]StockItem {
	stock := map[string]StockItem{}

	for i, row := range rows {

		if rows[i].Units < 0 {
			rows[i].Units = 0
		}

		if _, ok := stock[row.SKU]; ok {

			units := stock[rows[i].SKU].Units + rows[i].Units
			stock[rows[i].SKU] = StockItem{rows[i].SKU, units}
		} else {
			stock[rows[i].SKU] = rows[i]
		}

	}
	return stock
}

func main() {

	/*
			Вход: A: 3, A: -2, A: 4
		Выход: строки 3, 0, 4 → A: 7
	*/
	rows := []StockItem{
		{SKU: "A", Units: 3},
		{SKU: "A", Units: -2},
		{SKU: "A", Units: 4},
	}
	d := Receive(rows)
	fmt.Println(d)
	fmt.Println(rows)
}
