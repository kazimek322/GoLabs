package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// 1. Подключаемся к серверу
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Подключено к серверу")

	// 2. Вводим сообщение
	fmt.Print("Введите сообщение: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	message := scanner.Text()

	// 3. Отправляем сообщение
	conn.Write([]byte(message + "\n"))

	// 4. Читаем ответ
	reader := bufio.NewReader(conn)
	reply, _ := reader.ReadString('\n')

	// 5. Выводим ответ и закрываем соединение
	fmt.Println("Ответ сервера:", reply)
	fmt.Println("Соединение закрыто")
}
