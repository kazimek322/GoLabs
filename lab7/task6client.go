package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/gorilla/websocket"
)

func main() {
	// Подключаемся к серверу
	url := "ws://localhost:8080/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatal("Ошибка подключения:", err)
	}
	defer conn.Close()

	fmt.Println("Подключено к чату. Введите сообщение и нажмите Enter:")

	// Горутина для чтения сообщений ОТ СЕРВЕРА
	go func() {
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("Соединение закрыто")
				os.Exit(0)
			}
			fmt.Printf("\n[Чат]: %s\nВы: ", msg)
		}
	}()

	// Главный цикл — читаем ввод с клавиатуры и отправляем на сервер
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Вы: ")
		if scanner.Scan() {
			text := scanner.Text()
			if text == "exit" {
				break
			}
			conn.WriteMessage(websocket.TextMessage, []byte(text))
		}
	}
}
