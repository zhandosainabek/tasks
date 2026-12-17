package main

import "fmt"

// Ответы:
// 1) add1 возвращает функцию, которая помнит a (замыкание): add1(5)(3) == 8.
// 2) addAny: nums — коробки any, складывать число с коробкой нельзя (mismatched types int and any).
//    Открываем коробку через type switch: switch x := n.(type) { case int: ...; case float64: ... }.
//    Сумма в float64 (дробь в int не поместится), int превращаем через float64(x). Итог 4.025.
//    (Сначала написал for n := range nums — это индексы 0, 1, 2, сумма случайно 3.)
// 3) adder: n := 0 живёт в замыкании, каждый вызов прибавляет: 1, 3, 6.
//
// Доп. вопрос: addAny(1, "10", int64(5)). Я думал будет паника — нет: string и int64 не попадают
// ни в один case и молча пропускаются, вернётся 1. Тихо неверный результат хуже паники.
// any лучше вообще не использовать: либо разработчик поленился указать тип, либо типы реально разные —
// тогда обрабатывать каждый тип, а для неизвестных — default, который возвращает ошибку.

func main() {
	fmt.Println(add1(5)(3))
	fmt.Println(addAny(1, 1.5, 1.525))

	acc := adder()
	fmt.Println(acc(1))
	fmt.Println(acc(2))
	fmt.Println(acc(3))
}

func add1(a int) func(int) int {
	return func(b int) int {
		return a + b
	}
}

func addAny(nums ...any) any {
	var s float64
	for _, n := range nums {
		switch x := n.(type) {
		case int:
			s += float64(x)
		case float64:
			s += x
		}
	}
	return s
}

func adder() func(int) int {
	n := 0
	return func(d int) int {
		n += d
		return n
	}
}
