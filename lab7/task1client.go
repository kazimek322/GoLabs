package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Подключаемся к серверу
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Подключено к серверу")

	reader := bufio.NewReader(conn)
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Введите сообщение (Enter — отправить):")

	for scanner.Scan() {
		message := scanner.Text() + "\n"

		// Отправляем сообщение
		conn.Write([]byte(message))

		// Читаем ответ
		reply, _ := reader.ReadString('\n')
		fmt.Print("Ответ сервера: ", reply)
	}
}