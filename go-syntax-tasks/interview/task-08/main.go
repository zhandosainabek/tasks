package main

import "fmt"




/** Выбрать один вариант
 * 1) Ошибка компиляции
 * 2) Ошибка runtime
 * 3) Напечатает:
uno, dos, tres, cuatro, cinco, cinco, seís
 * 4) Напечатает:
uno, dos, tres, cinco, cinco, seís
 * 5) Напечатает:
cuatro, cinco, cinco, seís
 * 6) Напечатает:
uno, dos, cuatro, cinco, cinco, seís
 * 7) Напечатает:
cinco, cinco, seís
*/

// Ответ: 5) cuatro, cinco, cinco, seís
// В слайсе 3 элемента, i бывает только 0, 1, 2. Условие i > 2 ни разу не true — goto не срабатывает.
// i < 3 всегда true — каждый раз continue LOOP, fmt.Print(s) не вызывается ни разу.
// Цикл заканчивается, печатается "cuatro, ", потом строка с меткой LABEL.
// goto — прыжок в другое место кода, на практике почти не используют: спагетти-код.
//
// Доп. вопрос: break внутри select, который внутри for, выходит только из select, а не из цикла.
// Сталкивался с этим на практике. Чтобы выйти из цикла — return (или break с меткой: break LOOP).

func main() {
LOOP:
	for i, s := range []string{"uno, ", "dos, ", "tres, "} {
		if i > 2 {
			goto LABEL
		}
		if i < 3 {
			continue LOOP
		}
		fmt.Print(s)
	}
	fmt.Print("cuatro, ")
LABEL:
	fmt.Println("cinco, cinco, seís")
}