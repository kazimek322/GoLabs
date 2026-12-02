package main

import (
	"fmt"
	"math/rand"
	"time"
)

// Горутина 1: генерирует случайные числа
func generateNumbers(ch chan int) {
	for i := 0; i < 10; i++ {
		num := rand.Intn(100)
		ch <- num
		time.Sleep(300 * time.Millisecond)
	}
	close(ch)
}

// Горутина 2: читает числа и отправляет сообщения об их чётности
func checkParity(numbers chan int, messages chan string) {
	for num := range numbers {
		if num%2 == 0 {
			messages <- fmt.Sprintf("Число %d — чётное", num)
		} else {
			messages <- fmt.Sprintf("Число %d — нечётное", num)
		}
		time.Sleep(200 * time.Millisecond)
	}
	close(messages)
}

func main() {
	fmt.Println("=== Старт программы ===")

	// Создаём два канала
	numbers := make(chan int)
	messages := make(chan string)

	// Запускаем две горутины
	go generateNumbers(numbers)
	go checkParity(numbers, messages)

	// Считаем, сколько сообщений получено
	received := 0

	// Используем select для чтения из обоих каналов
	for received < 10 {
		select {
		case num, ok := <-numbers:
			if ok {
				fmt.Println("Получено число:", num)
			}
		case msg, ok := <-messages:
			if ok {
				fmt.Println("Сообщение:", msg)
				received++
			}
		}
	}

	fmt.Println("=== Все данные получены ===")
}
