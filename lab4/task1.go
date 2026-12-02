package main

import "fmt"

func averageAge(people map[string]int) float64 {
	if len(people) == 0 {
		return 0
	}

	sum := 0
	for _, age := range people {
		sum += age
	}
	return float64(sum) / float64(len(people))
}

func main() {
	
	people := map[string]int{
		"Иван":  25,
		"Мария": 30,
		"Пётр":  22,
	}

	
	people["Анна"] = 28

	fmt.Println("=== Все люди ===")
	for name, age := range people {
		fmt.Printf("%s — %d лет\n", name, age)
	}

	fmt.Println()
	fmt.Println("Средний возраст:", averageAge(people))
}
