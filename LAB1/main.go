package main

import (
	"fmt"
	"time"
)

func main() {

	now := time.Now()

	fmt.Println("Текущее время и дата:", now)

	fmt.Println("Форматированная дата:", now.Format("02.01.2006 15:04:05"))
	fmt.Println("Дата:", now.Format("02.01.2006"))
	fmt.Println("Время:", now.Format("15:04:05"))
	fmt.Println("Полная дата:", now.Format("Monday, 02 January 2006 15:04:05"))
}
