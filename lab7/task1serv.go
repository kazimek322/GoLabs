package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Ошибка запуска:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Сервер запущен на порту 8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Ошибка подключения:", err)
			continue
		}

		// Обслуживаем клиента в отдельной горутине
		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		// Читаем строку от клиента
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Клиент отключился")
			return
		}

		fmt.Print("Получено: ", message)

		reply := "Сообщение получено: " + message
		conn.Write([]byte(reply)) 
	}
}