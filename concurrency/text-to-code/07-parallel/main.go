// Задача 7 из text-to-code/tasks.md:
// Напиши функцию parallel(tasks []func(), limit int) — выполняет все tasks параллельно,
// но не более limit одновременно. Дожидается завершения всех.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func parallel(tasks []func(), limit int) {
	sem := make(chan struct{}, limit)
	defer close(sem)

	var wg sync.WaitGroup

	for _, task := range tasks {
		sem <- struct{}{}

		wg.Go(func() {
			defer func() { <-sem }()
			task()
		})
	}

	wg.Wait()

}

func main() {
	var running atomic.Int32 // сколько задач работает прямо сейчас
	var done atomic.Int32    // сколько задач закончено
	var tooMany atomic.Bool  // был ли момент, когда работало больше трёх

	tasks := make([]func(), 10)
	for i := range tasks {
		tasks[i] = func() {
			if running.Add(1) > 3 {
				tooMany.Store(true)
			}
			time.Sleep(100 * time.Millisecond) // «работа»
			running.Add(-1)
			done.Add(1)
		}
	}

	start := time.Now()
	parallel(tasks, 3)
	took := time.Since(start).Round(50 * time.Millisecond)

	fmt.Println("сделано задач:", done.Load(), "из", len(tasks))
	fmt.Println("время:", took)
	fmt.Println("лимит нарушен:", tooMany.Load())
}
