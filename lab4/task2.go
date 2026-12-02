package main

import "fmt"

func main() {
	
	people := map[string]int{
		"Иван":  25,
		"Мария": 30,
		"Пётр":  22,
		"Анна":  28,
	}

	fmt.Println("=== До удаления ===")
	for name, age := range people {
		fmt.Printf("%s — %d лет\n", name, age)
	}
	fmt.Println()

	nameToDelete := "Пётр"
	delete(people, nameToDelete)

	fmt.Println("=== После удаления ===")
	for name, age := range people {
		fmt.Printf("%s — %d лет\n", name, age)
	}
	fmt.Println()

	if _, ok := people[nameToDelete]; ok {
		fmt.Println(nameToDelete, "всё ещё в карте")
	} else {
		fmt.Println(nameToDelete, "удалён ")
	}
}
