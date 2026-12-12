// Задача 3 из text-to-code/tasks.md:
// Напиши workerPool(jobs <-chan string, n int) <-chan string — запускает n воркеров
// которые читают задачи из jobs, обрабатывают через process(job string) string
// и пишут результаты в выходной канал.
package main

import (
	"fmt"
	"sync"
	"time"
)

// process — «обработка» одной задачи: занимает 100 мс.
func process(job string) string {
	time.Sleep(100 * time.Millisecond)
	return job + ": готово"
}

func workerPool(jobs <-chan string, n int) <-chan string {
	var wg sync.WaitGroup
	results := make(chan string)

	for range n {
		wg.Go(func() {
			for job := range jobs {
				results <- process(job)
			}
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func main() {
	start := time.Now()
	jobs := make(chan string)
	results := workerPool(jobs, 3)

	go func() {
		defer close(jobs)

		for i := 1; i <= 9; i++ {
			jobs <- fmt.Sprintf("заказ %v", i)
		}
	}()

	for result := range results {
		fmt.Println(result)
	}

	fmt.Println("заняло время:", time.Since(start).Round(10*time.Millisecond))
}
