package main

import (
	"fmt"
)

func main() {
	// ============================================
	// СПОСОБ 1: Явное объявление с указанием типа
	// ============================================
	var age int = 25
	var price float64 = 99.99
	var name string = "Иван"
	var isStudent bool = true

	fmt.Println("Способ 1: Явное объявление")
	fmt.Println("Возраст (int):", age)
	fmt.Println("Цена (float64):", price)
	fmt.Println("Имя (string):", name)
	fmt.Println("Студент (bool):", isStudent)
	fmt.Println()

	// ============================================
	// СПОСОБ 2: Короткое объявление (:=)
	// ============================================
	city := "Москва"
	temperature := -5.5
	population := 13000000
	isCapital := true

	fmt.Println("Способ 2: Короткое объявление")
	fmt.Println("Город (string):", city)
	fmt.Println("Температура (float64):", temperature)
	fmt.Println("Население (int):", population)
	fmt.Println("Столица (bool):", isCapital)
	fmt.Println()

	// ============================================
	// СПОСОБ 3: Нулевые значения (без присваивания)
	// ============================================
	var counter int
	var ratio float64
	var message string
	var flag bool

	fmt.Println("Способ 3: Нулевые значения")
	fmt.Println("counter (int):", counter)
	fmt.Println("ratio (float64):", ratio)
	fmt.Println("message (string):", message)
	fmt.Println("flag (bool):", flag)
	fmt.Println()

	// ============================================
	// ВЫВОД ТИПОВ ПЕРЕМЕННЫХ через %T
	// ============================================
	fmt.Println("Типы переменных")
	fmt.Printf("age: %T\n", age)
	fmt.Printf("price: %T\n", price)
	fmt.Printf("name: %T\n", name)
	fmt.Printf("isStudent: %T\n", isStudent)
	fmt.Println()

	// ============================================
	// МНОЖЕСТВЕННОЕ ОБЪЯВЛЕНИЕ
	// ============================================
	var x, y, z int = 1, 2, 3
	a, b, c := "раз", "два", "три"

	fmt.Println("Множественное объявление")
	fmt.Println("x, y, z:", x, y, z)
	fmt.Println("a, b, c:", a, b, c)
	fmt.Println()

	// ============================================
	// ИЗМЕНЕНИЕ ЗНАЧЕНИЙ
	// ============================================
	age = 26
	name = "Пётр"

	fmt.Println("После изменения")
	fmt.Println("Новый возраст:", age)
	fmt.Println("Новое имя:", name)
}
