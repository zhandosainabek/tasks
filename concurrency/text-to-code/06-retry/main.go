// Задача 6 из text-to-code/tasks.md:
// Напиши функцию retry(fn func() error, attempts int, delay time.Duration) error —
// вызывает fn до attempts раз с задержкой delay между попытками.
// Возвращает последнюю ошибку если все попытки провалились.
package main

import (
	"fmt"
	"time"
)

func retry(fn func() error, attempts int, delay time.Duration) error {
	var err error

	for i := range attempts {
		if i > 0 {
			time.Sleep(delay)
		}

		err = fn()

		if err == nil {
			return nil
		}
	}

	return err
}

func main() {
	// Проверка 1: «база» оживает с третьей попытки.
	fmt.Println("--- база оживает с 3-й попытки")
	calls := 0
	start := time.Now()
	err := retry(func() error {
		calls++
		fmt.Println("попытка", calls)
		if calls < 3 {
			return fmt.Errorf("база недоступна (попытка %d)", calls)
		}
		return nil
	}, 5, 100*time.Millisecond)
	fmt.Println("вызовов:", calls, "время:", time.Since(start).Round(50*time.Millisecond), "ошибка:", err)

	// Проверка 2: «база» не оживает никогда.
	fmt.Println("--- база лежит всегда")
	calls = 0
	start = time.Now()
	err = retry(func() error {
		calls++
		fmt.Println("попытка", calls)
		return fmt.Errorf("база недоступна (попытка %d)", calls)
	}, 3, 100*time.Millisecond)
	fmt.Println("вызовов:", calls, "время:", time.Since(start).Round(50*time.Millisecond), "ошибка:", err)
}
