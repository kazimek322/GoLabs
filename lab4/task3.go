package main

import (
	"fmt"
	"strings"
)

func main() {
	
	var text string
	fmt.Print("Введите строку: ")
	fmt.Scan(&text)

	upper := strings.ToUpper(text)

	fmt.Println("Результат:", upper)
}
