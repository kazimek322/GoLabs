package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

// Реверс строки (с поддержкой кириллицы)
func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Воркер: читает задачи из канала, реверсирует, отправляет результат
func worker(id int, jobs chan string, results chan string, wg *sync.WaitGroup) {
	defer wg.Done()

	for line := range jobs {
		reversed := reverse(line)
		fmt.Printf("[Worker %d] %q → %q\n", id, line, reversed)
		results <- reversed
	}
}

func main() {
	
	var workerCount int
	fmt.Print("Введите количество воркеров: ")
	fmt.Scan(&workerCount)
	if workerCount <= 0 {
		workerCount = 1
	}
	fmt.Println()
	lines := readLines("input.txt")
	if len(lines) == 0 {
		fmt.Println("Файл input.txt не найден — используем тестовые строки.")
		lines = []string{
			"Hello, World!",
			"Привет, мир!",
			"Go — это круто",
			"Горутины и каналы",
			"Worker pool",
			"Параллельное программирование",
			"Каналы",
			"Строки",
			"Реверс",
			"Пул воркеров",
		}
	}

	fmt.Println("=== Входные строки ===")
	for _, line := range lines {
		fmt.Println(line)
	}
	fmt.Println()
	jobs := make(chan string)    // задачи (строки)
	results := make(chan string) // результаты
	var wg sync.WaitGroup
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	go func() {
		for _, line := range lines {
			jobs <- line
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var reversedLines []string
	for result := range results {
		reversedLines = append(reversedLines, result)
	}

	fmt.Println()
	fmt.Println("=== Результаты ===")
	for _, line := range reversedLines {
		fmt.Println(line)
	}

	// Сохраняем в файл
	writeLines("output.txt", reversedLines)
	fmt.Println()
	fmt.Println("Результаты сохранены в output.txt")
}

// Читает все строки из файла
func readLines(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		return nil
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

// Записывает строки в файл
func writeLines(filename string, lines []string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Ошибка записи:", err)
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, line := range lines {
		fmt.Fprintln(writer, line)
	}
	writer.Flush()
}
