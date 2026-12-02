package main

import "fmt"

type Person struct {
	name string
	age  int
}

func (p Person) info() {
	fmt.Printf("%s, %d лет\n", p.name, p.age)
}

func (p *Person) birthday() {
	p.age++
}

func main() {

	person := Person{name: "Иван", age: 25}
	person.info()
	person.birthday()
	person.info()
}
