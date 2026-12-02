package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Структура для JSON
type Data struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

// GET /hello
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "Привет! Это GET /hello")
}

// POST /data
func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Ошибка чтения", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var data Data
	if err := json.Unmarshal(body, &data); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	fmt.Println("=== Получены данные ===")
	fmt.Println("Name: ", data.Name)
	fmt.Println("Age:  ", data.Age)
	fmt.Println("Email:", data.Email)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"message": "Данные получены",
	})
}

func main() {
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/data", dataHandler)

	fmt.Println("HTTP-сервер запущен на http://localhost:8080")
	fmt.Println("GET  http://localhost:8080/hello")
	fmt.Println("POST http://localhost:8080/data")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Ошибка сервера:", err)
	}
}

// curl -X POST http://localhost:8080/data -H "Content-Type: application/json" -d "{\"name\":\"Максим\",\"age\":20,\"email\":\"maxim@mail.ru\"}"
