// Задача 5 из text-to-code/tasks.md:
// Напиши функцию rateLimit(in <-chan int, rps int) <-chan int — пропускает не более rps
// значений в секунду из входного канала.
package main

import (
	"fmt"
	"time"
)

// generate отдаёт числа от 1 до n так быстро, как их забирают. Менять не нужно.
func generate(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

func rateLimit(in <-chan int, rps int) <-chan int {
	out := make(chan int)
	ticker := time.NewTicker(time.Second / time.Duration(rps))

	go func() {
		defer close(out)
		defer ticker.Stop()

		for i := range in {
			<-ticker.C
			out <- i
		}
	}()

	return out
}

func main() {
	start := time.Now()

	for v := range rateLimit(generate(10), 5) { // не больше 5 значений в секунду
		fmt.Println("значение", v, "через", time.Since(start).Round(100*time.Millisecond))
	}

	fmt.Println("всего:", time.Since(start).Round(100*time.Millisecond))
}
