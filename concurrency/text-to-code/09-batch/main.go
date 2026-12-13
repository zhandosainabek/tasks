// Задача 9 из text-to-code/tasks.md:
// Напиши функцию batch(in <-chan int, size int, timeout time.Duration) <-chan []int —
// собирает значения из канала в батчи по size элементов или флашит батч
// если прошло timeout с последнего элемента.
package main

import (
	"fmt"
	"time"
)

func batch(in <-chan int, size int, timeout time.Duration) <-chan []int {
	out := make(chan []int)
	batch := make([]int, 0, size)

	flush := func() {
		if len(batch) == 0 {
			return
		}
		out <- batch
		batch = make([]int, 0, size)
	}

	go func() {
		defer close(out)

		for {
			select {
			case i, ok := <-in:
				if !ok {
					flush()
					return
				}
				batch = append(batch, i)
				if len(batch) == cap(batch) {
					flush()
				}
			case <-time.After(timeout):
				flush()
			}
		}
	}()

	return out
}

// passengers присылает числа 1–6 с паузами. Менять не нужно.
func passengers() <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= 5; i++ { // пятеро пришли сразу
			out <- i
		}
		time.Sleep(300 * time.Millisecond) // долго никого нет
		out <- 6                           // пришёл последний, и больше никого не будет
	}()
	return out
}

func main() {
	start := time.Now()
	var all [][]int

	for b := range batch(passengers(), 3, 100*time.Millisecond) {
		fmt.Println("батч", b, "через", time.Since(start).Round(50*time.Millisecond))
		all = append(all, b)
	}

	fmt.Println("все батчи ещё раз:", all) // должны быть те же, что выше
}
