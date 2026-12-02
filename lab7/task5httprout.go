package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Data struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Вызываем следующий обработчик
		next(w, r)

		// Логируем после выполнения
		duration := time.Since(start)
		fmt.Printf("[LOG] %s %s — %v\n", r.Method, r.URL.Path, duration)
	}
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

// GET /about
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "Это учебный HTTP-сервер на Go")
}

// GET /time
func timeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
		return
	}
	// Имитация долгой обработки
	time.Sleep(200 * time.Millisecond)
	fmt.Fprintf(w, "Текущее время: %s\n", time.Now().Format("15:04:05"))
}

func main() {
	// Регистрируем маршруты с middleware
	http.HandleFunc("/hello", loggingMiddleware(helloHandler))
	http.HandleFunc("/data", loggingMiddleware(dataHandler))
	http.HandleFunc("/about", loggingMiddleware(aboutHandler))
	http.HandleFunc("/time", loggingMiddleware(timeHandler))

	fmt.Println("HTTP-сервер запущен на http://localhost:8080")
	fmt.Println("GET  /hello")
	fmt.Println("POST /data")
	fmt.Println("GET  /about")
	fmt.Println("GET  /time")
	fmt.Println()
	fmt.Println("Логи будут появляться здесь:")
	fmt.Println("-----------------------------------")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Ошибка сервера:", err)
	}
}
