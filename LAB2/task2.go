package main

import "fmt"

// Функция определения знака числа
func sign(n int) string {
	if n > 0 {
		return "Positive"
	}
	if n < 0 {
		return "Negative"
	}
	return "Zero"
}

func main() {
	// Проверяем функцию на разных числах
	fmt.Println(sign(5))  // Positive
	fmt.Println(sign(-3)) // Negative
	fmt.Println(sign(0))  // Zero

	// Запрашиваем число у пользователя
	var number int
	fmt.Print("Введите число: ")
	fmt.Scan(&number)
	fmt.Println(sign(number))
}
