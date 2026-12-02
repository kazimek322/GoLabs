package main

import "fmt"

type Book struct {
	title  string
	author string
	year   int
}

func (b Book) String() string {
	return fmt.Sprintf("«%s» — %s (%d)", b.title, b.author, b.year)
}

func main() {
	book := Book{
		title:  "Война и мир",
		author: "Лев Толстой",
		year:   1869,
	}

	fmt.Println(book)
}
