// Задача 8 из text-to-code/tasks.md:
// Напиши функцию first(ctx context.Context, fns ...func(ctx context.Context) (int, error)) (int, error) —
// запускает все функции параллельно и возвращает результат первой которая завершилась без ошибки.
// Остальные отменяет через context.
package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"
)

type Result struct {
	res int
	err error
}

func first(ctx context.Context, fns ...func(ctx context.Context) (int, error)) (int, error) {
	if len(fns) == 0 {
		return 0, errors.New("пусто")
	}

	c, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make(chan Result, len(fns))

	for _, fn := range fns {
		go func() {
			r, e := fn(c)
			results <- Result{res: r, err: e}
		}()
	}

	var lastErr error

	for range len(fns) {
		result := <-results

		if result.err == nil {
			return result.res, result.err
		}

		lastErr = result.err
	}

	return 0, lastErr
}

// yandex находит машину за 300 мс.
func yandex(ctx context.Context) (int, error) {
	select {
	case <-time.After(300 * time.Millisecond):
		return 111, nil
	case <-ctx.Done():
		fmt.Println("  yandex: поиск отменён")
		return 0, ctx.Err()
	}
}

// uber находит машину за 100 мс.
func uber(ctx context.Context) (int, error) {
	select {
	case <-time.After(100 * time.Millisecond):
		return 222, nil
	case <-ctx.Done():
		fmt.Println("  uber: поиск отменён")
		return 0, ctx.Err()
	}
}

// broken сразу отвечает ошибкой.
func broken(ctx context.Context) (int, error) {
	return 0, errors.New("сервис сломан")
}

func main() {
	fmt.Println("--- 1. побеждает самый быстрый без ошибки")
	start := time.Now()
	car, err := first(context.Background(), yandex, uber, broken)
	fmt.Println("машина:", car, "ошибка:", err, "время:", time.Since(start).Round(50*time.Millisecond))
	time.Sleep(50 * time.Millisecond) // даём проигравшим время остановиться
	fmt.Println("горутин осталось:", runtime.NumGoroutine())

	fmt.Println("--- 2. сломаны все")
	start = time.Now()
	car, err = first(context.Background(), broken, broken)
	fmt.Println("машина:", car, "ошибка:", err, "время:", time.Since(start).Round(50*time.Millisecond))
	time.Sleep(50 * time.Millisecond)
	fmt.Println("горутин осталось:", runtime.NumGoroutine())

	fmt.Println("--- 3. пассажир передумал через 50 мс")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start = time.Now()
	car, err = first(ctx, yandex, uber)
	fmt.Println("машина:", car, "ошибка:", err, "время:", time.Since(start).Round(50*time.Millisecond))
	time.Sleep(50 * time.Millisecond)
	fmt.Println("горутин осталось:", runtime.NumGoroutine())
}
