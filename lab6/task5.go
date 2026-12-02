package main

import (
	"fmt"
	"sync"
	"time"
)

// Запрос к калькулятору
type Request struct {
	id     int
	a, b   float64
	op     string
	result chan float64 // канал для ответа
}

// Калькулятор: обрабатывает запросы из канала
func worker(id int, requests chan Request, wg *sync.WaitGroup) {
	defer wg.Done()

	for req := range requests {
		var result float64

		switch req.op {
		case "+":
			result = req.a + req.b
		case "-":
			result = req.a - req.b
		case "*":
			result = req.a * req.b
		case "/":
			if req.b == 0 {
				fmt.Printf("[Worker %d] Ошибка: деление на ноль (запрос %d)\n", id, req.id)
				req.result <- 0
				continue
			}
			result = req.a / req.b
		default:
			fmt.Printf("[Worker %d] Неизвестная операция: %s\n", id, req.op)
			req.result <- 0
			continue
		}

		// Имитация задержки вычисления
		time.Sleep(300 * time.Millisecond)

		fmt.Printf("[Worker %d] Запрос %d: %.1f %s %.1f = %.2f\n",
			id, req.id, req.a, req.op, req.b, result)

		req.result <- result
	}
}

func main() {
	fmt.Println("=== Многопоточный калькулятор ===")

	// Канал для запросов
	requests := make(chan Request)

	// Запускаем 3 воркера (3 горутины обрабатывают запросы параллельно)
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, requests, &wg)
	}

	// Клиент отправляет запросы
	go func() {
		operations := []struct {
			a, b float64
			op   string
		}{
			{10, 5, "+"},
			{10, 5, "-"},
			{10, 5, "*"},
			{10, 5, "/"},
			{7, 0, "/"}, // деление на ноль
			{3, 4, "+"},
			{20, 4, "/"},
			{2, 8, "*"},
		}

		for i, op := range operations {
			resultCh := make(chan float64)
			req := Request{
				id:     i + 1,
				a:      op.a,
				b:      op.b,
				op:     op.op,
				result: resultCh,
			}

			requests <- req
			result := <-resultCh
			fmt.Printf("Клиент: результат запроса %d = %.2f\n", req.id, result)
		}

		close(requests)
	}()

	// Ждём завершения всех воркеров
	wg.Wait()
	fmt.Println("=== Все запросы обработаны ===")
}
