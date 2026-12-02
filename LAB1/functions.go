package main

import (
	"fmt"
)

func sum(a float64, b float64) float64 {
	return a + b
}

func difference(a float64, b float64) float64 {
	return a - b
}

// ============================================
// ДОПОЛНИТЕЛЬНО: Произведение и частное
// ============================================
func multiply(a float64, b float64) float64 {
	return a * b
}

func divide(a float64, b float64) float64 {
	if b == 0 {
		fmt.Println("⚠️  Ошибка: деление на ноль!")
		return 0
	}
	return a / b
}

func main() {
	// Тестовые числа
	x := 15.75
	y := 4.25

	fmt.Println("=== Функции для работы с float64 ===")
	fmt.Println("Число x =", x)
	fmt.Println("Число y =", y)
	fmt.Println()

	resultSum := sum(x, y)
	resultDiff := difference(x, y)
	resultMult := multiply(x, y)
	resultDiv := divide(x, y)

	fmt.Println("=== Результаты ===")
	fmt.Printf("Сумма:          %s + %s = %s\n", format(x), format(y), format(resultSum))
	fmt.Printf("Разность:       %s - %s = %s\n", format(x), format(y), format(resultDiff))
	fmt.Printf("Произведение:   %s * %s = %s\n", format(x), format(y), format(resultMult))
	fmt.Printf("Частное:        %s / %s = %s\n", format(x), format(y), format(resultDiv))
	fmt.Println()

	a := 3.14
	b := 2.71

	fmt.Println("=== Другой пример ===")
	fmt.Println("a =", a, ", b =", b)
	fmt.Println("Сумма:", sum(a, b))
	fmt.Println("Разность:", difference(a, b))
	fmt.Println()

	total := sum(1.5, 2.5) + sum(3.0, 4.0)
	fmt.Println("=== Функция внутри выражения ===")
	fmt.Println("sum(1.5, 2.5) + sum(3.0, 4.0) =", total)
	fmt.Println()

	nested := sum(difference(10.0, 3.0), sum(2.0, 4.0))
	fmt.Println("=== Вложенный вызов ===")
	fmt.Println("sum(difference(10, 3), sum(2, 4)) =", nested)
	fmt.Println("Пояснение: difference(10, 3) = 7, sum(2, 4) = 6, sum(7, 6) = 13")
	fmt.Println()

	fmt.Println("=== Отрицательные числа ===")
	fmt.Println("sum(-5.5, 3.2) =", sum(-5.5, 3.2))
	fmt.Println("difference(-5.5, 3.2) =", difference(-5.5, 3.2))
	fmt.Println("difference(3.2, -5.5) =", difference(3.2, -5.5))
}

func format(f float64) string {
	return fmt.Sprintf("%g", f)
}
