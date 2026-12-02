package main

import (
	"fmt"
)

func main() {
	// ============================================
	// 1. СОЗДАЁМ ДВА ЦЕЛЫХ ЧИСЛА
	// ============================================
	a := 17
	b := 5

	fmt.Println("=== Арифметические операции ===")
	fmt.Println("Число a =", a)
	fmt.Println("Число b =", b)
	fmt.Println()

	// ============================================
	// 2. ОСНОВНЫЕ АРИФМЕТИЧЕСКИЕ ОПЕРАЦИИ
	// ============================================
	sum := a + b       // сложение
	diff := a - b      // вычитание
	product := a * b   // умножение
	quotient := a / b  // целочисленное деление
	remainder := a % b // остаток от деления

	fmt.Println("=== Результаты операций ===")
	fmt.Printf("%d + %d = %d\n", a, b, sum)
	fmt.Printf("%d - %d = %d\n", a, b, diff)
	fmt.Printf("%d * %d = %d\n", a, b, product)
	fmt.Printf("%d / %d = %d (целочисленное деление)\n", a, b, quotient)
	fmt.Printf("%d %% %d = %d (остаток)\n", a, b, remainder)
	fmt.Println()

	// ============================================
	// 3. ТОЧНОЕ ДЕЛЕНИЕ ЧЕРЕЗ float64
	// ============================================
	// Чтобы получить точный результат деления,
	// нужно преобразовать числа в float64
	exactQuotient := float64(a) / float64(b)

	fmt.Println("=== Точное деление ===")
	fmt.Printf("%d / %d = %.4f (точное деление)\n", a, b, exactQuotient)
	fmt.Println()

	// ============================================
	// 4. ПРОВЕРКА: ЧТО ТАКОЕ ЦЕЛОЧИСЛЕННОЕ ДЕЛЕНИЕ
	// ============================================
	fmt.Println("=== Пояснение ===")
	fmt.Printf("17 / 5 = %d, потому что 5*3 = 15, а 17-15 = %d (остаток)\n",
		quotient, remainder)
	fmt.Println()

	// ============================================
	// 5. РАБОТА С ДРУГИМИ ЧИСЛАМИ
	// ============================================
	x := 100
	y := 7

	fmt.Println("=== Другой пример ===")
	fmt.Println("x =", x, ", y =", y)
	fmt.Printf("%d + %d = %d\n", x, y, x+y)
	fmt.Printf("%d - %d = %d\n", x, y, x-y)
	fmt.Printf("%d * %d = %d\n", x, y, x*y)
	fmt.Printf("%d / %d = %d (целое)\n", x, y, x/y)
	fmt.Printf("%d %% %d = %d (остаток)\n", x, y, x%y)
	fmt.Printf("%d / %d = %.4f (точное)\n", x, y, float64(x)/float64(y))
	fmt.Println()

	// ============================================
	// 6. ОПЕРАЦИИ С ОТРИЦАТЕЛЬНЫМИ ЧИСЛАМИ
	// ============================================
	m := -20
	n := 6

	fmt.Println("=== Отрицательные числа ===")
	fmt.Println("m =", m, ", n =", n)
	fmt.Printf("%d + %d = %d\n", m, n, m+n)
	fmt.Printf("%d - %d = %d\n", m, n, m-n)
	fmt.Printf("%d * %d = %d\n", m, n, m*n)
	fmt.Printf("%d / %d = %d\n", m, n, m/n)
	fmt.Printf("%d %% %d = %d\n", m, n, m%n)
	fmt.Println()

	// ============================================
	// 7. ИНКРЕМЕНТ И ДЕКРЕМЕНТ
	// ============================================
	counter := 10

	fmt.Println("=== Инкремент и декремент ===")
	fmt.Println("Начальное значение:", counter)

	counter++ // увеличить на 1
	fmt.Println("После counter++:", counter)

	counter-- // уменьшить на 1
	fmt.Println("После counter--:", counter)

	counter += 5 // увеличить на 5
	fmt.Println("После counter += 5:", counter)

	counter -= 3 // уменьшить на 3
	fmt.Println("После counter -= 3:", counter)

	counter *= 2 // умножить на 2
	fmt.Println("После counter *= 2:", counter)

	counter /= 4 // разделить на 4
	fmt.Println("После counter /= 4:", counter)
}
