// Найти все ошибки,даже если просто не нравится как написано
// Задача от компании ВБ

// Ревью (своими словами):
// Вывод: Error: panic: runtime error: index out of range [0] with length 0
//  1. var res []string — nil-слайс длины 0, res[i] = ... -> паника. Нужно make([]string, 5) или append.
//  2. Паника ловится recover -> errCh -> select возвращает ошибку. Но wg.Done() стоит после f() —
//     при панике не вызовется, горутина с wg.Wait() висит вечно: утечка. Нужно defer wg.Done() первой строкой.
//  3. Таймаут: runFunc вернула "timeout", а f продолжает работать в фоне, остановить нечем
//     (как платёж, который всё равно спишется). Нужно передавать в f контекст и проверять ctx.Done().
//  4. res после таймаута заполнен наполовину и продолжает меняться в фоне — гонка данных
//     (go run -race: DATA RACE). При ошибке не отдавать res наружу.
//  5. WaitGroup для одной горутины лишний: убрать wg и вторую горутину с wg.Wait()/close(done) —
//     select и так ждёт канал. Хватит одного канала errCh (nil = успех).
//  6. done <- true и ещё close(done) — двойной сигнал; для сигнала chan struct{}, а не chan bool.
//  7. Мелочи: смешаны пробелы и табы (gofmt), fmt.Errorf без форматирования -> errors.New,
//     таймаут 3 секунды захардкожен — передавать параметром; имя doSomething ничего не говорит.
package main

import (
	"fmt"
	"sync"
	"time"
)

func doSomething() ([]string, error) {
    var res []string 
	err := runFunc(func() {
		for i := 0; i < 5; i++ {
			res[i] = fmt.Sprintf("result %d", i)
		}
	})
	return res, err
}

func runFunc(f func()) error {
	var wg sync.WaitGroup
	errCh := make(chan error, 1)
	done := make(chan bool, 1)

	wg.Add(1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				errCh <- fmt.Errorf("panic: %v", r)
			}
		}()

		f()
		done <- true
		wg.Done()
	}()

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case err := <-errCh:
		return err
	case <-time.After(3 * time.Second):
		return fmt.Errorf("timeout")
	}
}

func main() {
	res, err := doSomething()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(res)
}