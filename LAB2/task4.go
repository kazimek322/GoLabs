package main

import "fmt"

// Функция: длина строки
func length(s string) int {
	return len(s)
}

func main() {
	fmt.Println(length("Hello"))  // 5
	fmt.Println(length("Привет")) // 12
	fmt.Println(length(""))       // 0
}
