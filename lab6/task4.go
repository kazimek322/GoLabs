package main

import (
	"fmt"
	"sync"
)

// Счётчик с мьютексом
type Counter struct {
	mu    sync.Mutex
	value int
}

// Увеличить счётчик (с защитой)
func (c *Counter) IncrementSafe() {
	c.mu.Lock()   // блокируем
	c.value++     // изменяем
	c.mu.Unlock() // разблокируем
}

// Увеличить счётчик (без защиты)
func (c *Counter) IncrementUnsafe() {
	c.value++ // просто меняем — опасно!
}

func main() {
	const goroutines = 1000
	const iterations = 1000
	fmt.Println("=== Без мьютекса ===")
	unsafeCounter := Counter{}

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				unsafeCounter.IncrementUnsafe()
			}
		}()
	}

	wg.Wait()
	fmt.Println("Ожидалось:", goroutines*iterations)
	fmt.Println("Получилось:", unsafeCounter.value)
	fmt.Println()

	fmt.Println("=== С мьютексом ===")
	safeCounter := Counter{}

	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				safeCounter.IncrementSafe()
			}
		}()
	}

	wg.Wait()
	fmt.Println("Ожидалось:", goroutines*iterations)
	fmt.Println("Получилось:", safeCounter.value)
}
