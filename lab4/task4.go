package main

import "fmt"

func main() {
	
	var n int
	fmt.Print("Сколько чисел вы хотите сложить? ")
	fmt.Scan(&n)

	sum := 0
	for i := 0; i < n; i++ {
		var num int
		fmt.Printf("Введите число %d: ", i+1)
		fmt.Scan(&num)
		sum += num
	}

	fmt.Println("Сумма:", sum)
}
