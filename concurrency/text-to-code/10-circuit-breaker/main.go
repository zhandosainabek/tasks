// Задача 10 из text-to-code/tasks.md:
// Напиши структуру CircuitBreaker с методом Call(fn func() error) error —
// если fn падает более 3 раз подряд, следующие вызовы сразу возвращают ошибку не вызывая fn.
// Сбрасывается после 5 секунд.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrOpen возвращает Call, когда автомат выключен и fn не вызывается.
var ErrOpen = errors.New("автомат выключен")

type CircuitBreaker struct {
	attempts    int
	off         bool
	turnedOffAt time.Time
	mx          sync.RWMutex
}

func (cb *CircuitBreaker) isPaused() (res bool) {
	cb.mx.RLock()
	res = cb.off && time.Since(cb.turnedOffAt) < 5*time.Second
	cb.mx.RUnlock()
	return res
}

func (cb *CircuitBreaker) Process(err error) {
	cb.mx.Lock()

	if err == nil {
		cb.attempts = 0
		cb.off = false
		cb.mx.Unlock()
		return
	}

	if cb.attempts == 3 {
		cb.off = true
		cb.turnedOffAt = time.Now()
	} else {
		cb.attempts++
	}

	cb.mx.Unlock()
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	if cb.isPaused() {
		return ErrOpen
	}

	err := fn()
	cb.Process(err)

	return err
}

// Сервисы для проверки. Менять не нужно.
func broken() error {
	fmt.Print("[сервис вызван] ")
	return errors.New("сервис упал")
}

func healthy() error {
	fmt.Print("[сервис вызван] ")
	return nil
}

func slow() error {
	time.Sleep(100 * time.Millisecond)
	return nil
}

func main() {
	fmt.Println("--- 1. сервис лежит, вызываем 6 раз")
	cb := &CircuitBreaker{}
	for i := 1; i <= 6; i++ {
		fmt.Print("вызов ", i, ": ")
		fmt.Println("ошибка:", cb.Call(broken))
	}

	fmt.Println("--- 2. прошло 5 секунд, сервис починили")
	time.Sleep(5100 * time.Millisecond)
	fmt.Println("ошибка:", cb.Call(healthy))

	fmt.Println("--- 3. падает по 3 раза, но между ними один успех")
	cb = &CircuitBreaker{}
	for i, fn := range []func() error{broken, broken, broken, healthy, broken, broken, broken, healthy} {
		fmt.Print("вызов ", i+1, ": ")
		fmt.Println("ошибка:", cb.Call(fn))
	}

	fmt.Println("--- 4. десять горутин сразу, каждый вызов длится 100 мс")
	cb = &CircuitBreaker{}
	start := time.Now()
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { cb.Call(slow) })
	}
	wg.Wait()
	fmt.Println("время:", time.Since(start).Round(100*time.Millisecond))
}
