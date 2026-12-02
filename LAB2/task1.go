package main

import (
	"fmt"
)

func chet(n int) bool {
	return n%2 == 0
}

func evenOddText(n int) string {
	if chet(n) {
		return "чётное"
	}
	return "нечётное"
}

func main() {

	var number int

	fmt.Println("=== Определение чётности числа ===")
	fmt.Print("Введите целое число: ")
	fmt.Scan(&number)
	fmt.Println()

	fmt.Printf("Вы ввели число: %d\n", number)

	// Способ 1: через if / else
	if number%2 == 0 {
		fmt.Printf("Число %d — чётное ✅\n", number)
	} else {
		fmt.Printf("Число %d — нечётное ❌\n", number)
	}
	fmt.Println()

	fmt.Println("=== Через функцию ===")
	fmt.Printf("Число %d — %s\n", number, evenOddText(number))
	fmt.Println()

	fmt.Println("=== Дополнительно ===")
	fmt.Printf("Остаток от деления на 2: %d\n", number%2)
	fmt.Printf("Модуль числа: %d\n", abs(number))

	if number%3 == 0 {
		fmt.Printf("Число %d делится на 3\n", number)
	}
	if number%5 == 0 {
		fmt.Printf("Число %d делится на 5\n", number)
	}
	if number%10 == 0 {
		fmt.Printf("Число %d делится на 10\n", number)
	}
	fmt.Println()

	fmt.Println("=== Знак числа ===")
	if number > 0 {
		fmt.Printf("Число %d — положительное\n", number)
	} else if number < 0 {
		fmt.Printf("Число %d — отрицательное\n", number)
	} else {
		fmt.Println("Число равно нулю")
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
