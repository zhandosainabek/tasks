// Задача 1 из text-to-code/tasks.md:
// Напиши две функции: generate(nums ...int) <-chan int — кладёт числа в канал,
// и square(in <-chan int) <-chan int — читает из канала и возвращает квадраты.
// Соедини их в pipeline.
package main

import (
	"fmt"
)

func generate(nums ...int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for _, n := range nums {
			out <- n
		}
	}()

	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)

		for n := range in {
			out <- n * n
		}
	}()

	return out
}

func main() {
	nums := []int{1, 2, 3, 4}

	for n := range square(generate(nums...)) {
		fmt.Println(n)
	}
}
