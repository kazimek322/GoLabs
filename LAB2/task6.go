package main

import "fmt"

// Функция: среднее значение двух целых чисел
func average(a, b int) float64 {
	return float64(a+b) / 2
}

func main() {
	fmt.Println(average(10, 20)) // 15
	fmt.Println(average(3, 8))   // 5.5
}
