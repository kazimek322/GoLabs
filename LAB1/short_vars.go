package main

import (
	"fmt"
)

func main() {
	// ============================================
	// 1. ПРОСТЫЕ ПЕРЕМЕННЫЕ ЧЕРЕЗ :=
	// ============================================
	// Go сам определяет тип по значению справа

	name := "Иван"    // string
	age := 25         // int
	height := 1.75    // float64
	isStudent := true // bool

	fmt.Println("=== Простые переменные через := ===")
	fmt.Println("Имя:", name)
	fmt.Println("Возраст:", age)
	fmt.Println("Рост:", height)
	fmt.Println("Студент:", isStudent)
	fmt.Println()

	// ============================================
	// 2. ВЫВОД ТИПОВ ПЕРЕМЕННЫХ
	// ============================================
	fmt.Println("=== Типы переменных ===")
	fmt.Printf("name: %T\n", name)
	fmt.Printf("age: %T\n", age)
	fmt.Printf("height: %T\n", height)
	fmt.Printf("isStudent: %T\n", isStudent)
	fmt.Println()

	// ============================================
	// 3. МНОЖЕСТВЕННОЕ ОБЪЯВЛЕНИЕ ЧЕРЕЗ :=
	// ============================================
	x, y, z := 1, 2, 3
	firstName, lastName := "Иван", "Петров"
	isAdmin, isActive := true, false

	fmt.Println("=== Множественное объявление ===")
	fmt.Println("x, y, z:", x, y, z)
	fmt.Println("Имя и фамилия:", firstName, lastName)
	fmt.Println("Админ и активен:", isAdmin, isActive)
	fmt.Println()

	// ============================================
	// 4. РАЗНЫЕ ТИПЫ В ОДНОЙ СТРОКЕ
	// ============================================
	title, year, rating, isNew := "Go для начинающих", 2026, 4.9, true

	fmt.Println("=== Разные типы в одной строке ===")
	fmt.Println("Название:", title)
	fmt.Println("Год:", year)
	fmt.Println("Рейтинг:", rating)
	fmt.Println("Новинка:", isNew)
	fmt.Printf("Типы: %T, %T, %T, %T\n", title, year, rating, isNew)
	fmt.Println()

	// ============================================
	// 5. ОБМЕН ЗНАЧЕНИЯМИ ЧЕРЕЗ :=
	// ============================================
	a, b := 10, 20
	fmt.Println("=== Обмен значениями ===")
	fmt.Println("До обмена: a =", a, ", b =", b)
	a, b = b, a
	fmt.Println("После обмена: a =", a, ", b =", b)
	fmt.Println()

	// ============================================
	// 6. := ВНУТРИ УСЛОВИЙ И ЦИКЛОВ
	// ============================================
	fmt.Println("=== := в условных конструкциях ===")

	// Внутри if
	if score := 85; score >= 80 {
		fmt.Println("Отлично! Ваш балл:", score)
	}

	// Внутри for
	fmt.Println("Числа от 1 до 5:")
	for i := 1; i <= 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()
	fmt.Println()

	// ============================================
	// 7. ИЗМЕНЕНИЕ ЗНАЧЕНИЙ (=, а не :=)
	// ============================================
	counter := 0
	fmt.Println("=== Изменение значений через = ===")
	fmt.Println("Начало:", counter)

	counter = 5
	fmt.Println("После counter = 5:", counter)

	counter = counter + 10
	fmt.Println("После counter = counter + 10:", counter)

	counter += 5
	fmt.Println("После counter += 5:", counter)

	counter++
	fmt.Println("После counter++:", counter)
}
