// Задача 2 из text-to-code/tasks.md:
// Напиши функцию fanOut(in <-chan int, n int) []<-chan int — читает из одного канала
// и распределяет значения по n выходным каналам равномерно.
package main

import (
	"fmt"
	"sync"
)

func fanOut(in <-chan int, n int) []<-chan int {
	outs := make([]chan int, n)

	for i := range n {
		outs[i] = make(chan int)
	}

	go func() {
		defer func() {
			for _, out := range outs {
				close(out)
			}
		}()

		counter := 0

		for v := range in {
			i := counter % n
			counter++
			outs[i] <- v
		}
	}()

	result := make([]<-chan int, n)

	for i := range outs {
		result[i] = outs[i]
	}

	return result
}

func main() {
	in := make(chan int)
	outs := fanOut(in, 3)
	var wg sync.WaitGroup

	for i, out := range outs {
		wg.Go(func() {
			for v := range out {
				fmt.Printf("Канал №%v вернул %v\n", i, v)
			}
		})
	}

	for i := 1; i <= 9; i++ {
		in <- i
	}

	close(in)
	wg.Wait()
}
