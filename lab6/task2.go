package main

import "fmt"

// Генератор: отправляет первые n чисел Фибоначчи в канал
func generateFibonacci(n int, ch chan int) {
	a, b := 0, 1
	for i := 0; i < n; i++ {
		ch <- a       // отправляем число в канал
		a, b = b, a+b // следующее число Фибоначчи
	}
	close(ch) // закрываем канал: больше чисел не будет
}

func main() {
	// Создаём канал для целых чисел
	ch := make(chan int)

	// Запускаем генератор в горутине
	go generateFibonacci(10, ch)

	// Читаем из канала, пока он не закрыт
	for num := range ch {
		fmt.Println(num)
	}

	fmt.Println("Готово: все числа получены")
}
