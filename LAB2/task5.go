package main

import "fmt"

// Структура прямоугольника
type Rectangle struct {
	width  float64
	height float64
}

// Метод: площадь прямоугольника
func (r Rectangle) area() float64 {
	return r.width * r.height
}

func main() {
	// Создаём прямоугольник 5 × 3
	rect := Rectangle{width: 5, height: 3}

	// Выводим площадь
	fmt.Println("Площадь:", rect.area()) // 15
}
