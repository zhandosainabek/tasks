// Задача 4 из text-to-code/tasks.md:
// Напиши функцию fetchWithTimeout(url string, timeout time.Duration) (string, error) —
// делает HTTP GET запрос и возвращает ошибку если не уложился в timeout. Используй context.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

// handler — маленький сервер для проверки. Его менять не нужно.
func handler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/fast":
		fmt.Fprint(w, "привет!")
	case "/slow":
		time.Sleep(2 * time.Second) // сервер долго думает
		fmt.Fprint(w, "извини, что долго")
	default:
		http.Error(w, "нет такой страницы", http.StatusNotFound)
	}
}

func fetchWithTimeout(url string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)

	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)

	if err != nil {
		return "", err
	}

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)

	if err != nil {
		return "", err
	}

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("сервер ответил %d", res.StatusCode)
	}

	return string(body), nil
}

// check вызывает твою функцию и печатает, что получилось.
func check(url string, timeout time.Duration) {
	start := time.Now()
	text, err := fetchWithTimeout(url, timeout)
	took := time.Since(start).Round(100 * time.Millisecond)
	fmt.Printf("таймаут %-5v → за %-5v ответ: %q ошибка: %v\n", timeout, took, text, err)
}

func main() {
	server := httptest.NewServer(http.HandlerFunc(handler))

	check(server.URL+"/fast", 300*time.Millisecond)
	check(server.URL+"/slow", 300*time.Millisecond)
	check(server.URL+"/slow", 5*time.Second)
	check(server.URL+"/missing", 300*time.Millisecond)
}
