package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var clients = make(map[*websocket.Conn]bool)
var mu sync.Mutex

func handleConnections(w http.ResponseWriter, r *http.Request) {
	// Апгрейд HTTP до WebSocket
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer ws.Close()

	// Добавляем клиента в список
	mu.Lock()
	clients[ws] = true
	mu.Unlock()
	fmt.Println("Новый клиент подключен")

	// Слушаем сообщения от этого клиента
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			// Клиент отключился
			mu.Lock()
			delete(clients, ws)
			mu.Unlock()
			fmt.Println("Клиент отключен")
			break
		}

		fmt.Printf("Получено: %s\n", msg)

		// Рассылаем всем
		mu.Lock()
		for client := range clients {
			err := client.WriteMessage(websocket.TextMessage, msg)
			if err != nil {
				client.Close()
				delete(clients, client)
			}
		}
		mu.Unlock()
	}
}

func main() {
	http.HandleFunc("/ws", handleConnections)

	fmt.Println("Сервер чата запущен на ws://localhost:8080/ws")
	http.ListenAndServe(":8080", nil)
}
