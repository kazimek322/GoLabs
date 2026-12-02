package main

import "fmt"

func main() {

	var n int
	fmt.Print("Сколько чисел? ")
	fmt.Scan(&n)

	numbers := make([]int, n)

	fmt.Println("Введите числа:")
	for i := 0; i < n; i++ {
		fmt.Scan(&numbers[i])
	}

	fmt.Println("В обратном порядке:")
	for i := n - 1; i >= 0; i-- {
		fmt.Print(numbers[i], " ")
	}
	fmt.Println()
}
