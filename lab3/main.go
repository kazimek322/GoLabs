package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab3/mathutils"
	"lab3/stringutils"
)

func main() {
	// ===== Задачи 1 и 2: факториал через пакет mathutils =====
	fmt.Println("=== Задачи 1-2: Факториал ===")
	fmt.Print("Введите число: ")
	input := readLine()

	n, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println("Ошибка: нужно ввести целое число")
	} else {
		fact, err := mathutils.Factorial(n)
		if err != nil {
			fmt.Println("Ошибка:", err)
		} else {
			fmt.Printf("%d! = %d\n", n, fact)
		}
	}
	fmt.Println()

	// ===== Задача 3: переворот строки через пакет stringutils =====
	fmt.Println("=== Задача 3: Переворот строки ===")
	fmt.Print("Введите строку: ")
	line := readLine()
	fmt.Printf("Перевёрнутая: %s\n", stringutils.Reverse(line))
	fmt.Println()

	// ===== Задача 4: массив из 5 целых чисел =====
	fmt.Println("=== Задача 4: Массив из 5 целых чисел ===")
	var arr [5]int
	for i := 0; i < len(arr); i++ {
		arr[i] = (i + 1) * 10 // заполняем значениями 10, 20, 30, 40, 50
	}
	fmt.Println("Массив:", arr)
	fmt.Println()

	// ===== Задача 5: срез из массива, добавление и удаление =====
	fmt.Println("=== Задача 5: Срез из массива ===")
	slice := arr[:]          // срез из массива
	fmt.Println("Исходный срез:      ", slice)

	slice = append(slice, 60, 70) // добавление в конец
	fmt.Println("После добавления:   ", slice)

	// Удаление элемента с индексом 2 (значение 30)
	idx := 2
	slice = append(slice[:idx], slice[idx+1:]...)
	fmt.Println("После удаления [2]: ", slice)
	fmt.Println()

	// ===== Задача 6: самая длинная строка в срезе =====
	fmt.Println("=== Задача 6: Самая длинная строка ===")
	lines := []string{"ljv", "пfsafsafa", "fsaf", "интернет", "я"}
	fmt.Println("Срез строк:", lines)
	fmt.Println("Самая длинная:", stringutils.Longest(lines))
}

// readLine читает одну строку из stdin.
func readLine() string {
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}