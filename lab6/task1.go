package main

import (
	"fmt"
	"math/rand"
	"time"
)

// 1. Факториал
func factorial(n int) {
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
		time.Sleep(300 * time.Millisecond)
		fmt.Printf("Факториал: шаг %d, результат %d\n", i, result)
	}
	fmt.Println("Факториал готов:", result)
}

// 2. Случайные числа
func randomNumbers(count int) {
	for i := 1; i <= count; i++ {
		num := rand.Intn(100)
		time.Sleep(400 * time.Millisecond)
		fmt.Printf("Случайное %d: %d\n", i, num)
	}
	fmt.Println("Случайные числа готовы")
}

// 3. Сумма числового ряда
func sumSeries(n int) {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
		time.Sleep(350 * time.Millisecond)
		fmt.Printf("Сумма: шаг %d, сумма %d\n", i, sum)
	}
	fmt.Println("Сумма ряда готова:", sum)
}

func main() {
	fmt.Println("=== Старт программы ===")
	start := time.Now()

	go factorial(5)
	go randomNumbers(3)
	go sumSeries(5)

	time.Sleep(3 * time.Second)

	fmt.Println("=== Все горутины завершены ===")
	fmt.Println("Общее время:", time.Since(start))
}
