package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var db *sql.DB

// Централизованная обработка ошибок
func sendError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func main() {
	connStr := "user=postgres password=vaca119 dbname=lab8_db sslmode=disable"
	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		panic(err)
	}

	http.HandleFunc("/users", handleUsers)
	http.HandleFunc("/users/", handleUserByID)
	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// GET (список + пагинация + фильтрация) и POST (создание)
func handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Параметры фильтрации и пагинации
		nameFilter := r.URL.Query().Get("name")
		limitStr := r.URL.Query().Get("limit")
		offsetStr := r.URL.Query().Get("offset")

		query := "SELECT id, name, age FROM users WHERE 1=1"
		args := []interface{}{}
		argCount := 1

		if nameFilter != "" {
			query += fmt.Sprintf(" AND name ILIKE $%d", argCount)
			args = append(args, "%"+nameFilter+"%")
			argCount++
		}

		// Добавляем пагинацию (по умолчанию 10, если не указано)
		limit := 10
		offset := 0
		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			}
		}
		if offsetStr != "" {
			if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
				offset = o
			}
		}
		query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount, argCount+1)
		args = append(args, limit, offset)

		rows, err := db.Query(query, args...)
		if err != nil {
			sendError(w, "Ошибка базы данных: "+err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		users := []User{}
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.Age); err != nil {
				sendError(w, "Ошибка чтения данных", http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)

	case http.MethodPost:
		var newUser User
		if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
			sendError(w, "Неверный JSON", http.StatusBadRequest)
			return
		}

		// Валидация
		if strings.TrimSpace(newUser.Name) == "" {
			sendError(w, "Имя не может быть пустым", http.StatusBadRequest)
			return
		}
		if newUser.Age < 1 || newUser.Age > 150 {
			sendError(w, "Возраст должен быть от 1 до 150", http.StatusBadRequest)
			return
		}

		// Проверка на дубликат
		var exists bool
		db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE name = $1)", newUser.Name).Scan(&exists)
		if exists {
			sendError(w, "Пользователь с таким именем уже существует", http.StatusConflict)
			return
		}

		err := db.QueryRow("INSERT INTO users (name, age) VALUES ($1, $2) RETURNING id",
			newUser.Name, newUser.Age).Scan(&newUser.ID)
		if err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newUser)

	default:
		sendError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}

// GET, PUT, DELETE для конкретного ID
func handleUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendError(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	var u User
	err = db.QueryRow("SELECT id, name, age FROM users WHERE id = $1", id).Scan(&u.ID, &u.Name, &u.Age)
	if err == sql.ErrNoRows {
		sendError(w, "Пользователь не найден", http.StatusNotFound)
		return
	} else if err != nil {
		sendError(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(u)

	case http.MethodPut:
		var updatedUser User
		if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
			sendError(w, "Неверный JSON", http.StatusBadRequest)
			return
		}

		// Валидация при обновлении
		if strings.TrimSpace(updatedUser.Name) == "" || updatedUser.Age < 1 || updatedUser.Age > 150 {
			sendError(w, "Неверные данные (пустое имя или возраст вне 1-150)", http.StatusBadRequest)
			return
		}

		_, err := db.Exec("UPDATE users SET name = $1, age = $2 WHERE id = $3",
			updatedUser.Name, updatedUser.Age, id)
		if err != nil {
			sendError(w, "Ошибка обновления", http.StatusInternalServerError)
			return
		}
		updatedUser.ID = id

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updatedUser)

	case http.MethodDelete:
		_, err := db.Exec("DELETE FROM users WHERE id = $1", id)
		if err != nil {
			sendError(w, "Ошибка удаления", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		sendError(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}
