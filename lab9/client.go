package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var baseURL = "http://localhost:8080"
var token string

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== МЕНЮ КЛИЕНТА ===")
		fmt.Println("1. Показать всех пользователей")
		fmt.Println("2. Найти пользователя по ID")
		fmt.Println("3. Добавить пользователя")
		fmt.Println("4. Обновить пользователя")
		fmt.Println("5. Удалить пользователя")
		fmt.Println("6. Войти (авторизация)")
		fmt.Println("0. Выход")
		fmt.Print("Выберите действие: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			getAllUsers()
		case "2":
			getUserByID(reader)
		case "3":
			createUser(reader)
		case "4":
			updateUser(reader)
		case "5":
			deleteUser(reader)
		case "6":
			login(reader)
		case "0":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Неверный выбор.")
		}
	}
}

func doRequest(method, url string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(method, baseURL+url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := &http.Client{}
	return client.Do(req)
}

func handleResponse(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var errData map[string]string
		json.Unmarshal(body, &errData)
		return nil, fmt.Errorf("Ошибка сервера (%d): %s", resp.StatusCode, errData["error"])
	}
	return body, nil
}

func getAllUsers() {
	resp, err := doRequest("GET", "/users", nil)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	body, err := handleResponse(resp)
	if err != nil {
		fmt.Println(err)
		return
	}
	var users []User
	json.Unmarshal(body, &users)
	fmt.Println("\n--- Список пользователей ---")
	if len(users) == 0 {
		fmt.Println("Список пуст.")
	}
	for _, u := range users {
		fmt.Printf("ID: %d | Имя: %s | Возраст: %d\n", u.ID, u.Name, u.Age)
	}
}

func getUserByID(reader *bufio.Reader) {
	fmt.Print("Введите ID: ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	resp, err := doRequest("GET", "/users/"+idStr, nil)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	body, err := handleResponse(resp)
	if err != nil {
		fmt.Println(err)
		return
	}
	var u User
	json.Unmarshal(body, &u)
	fmt.Printf("Найден: ID %d | %s | %d лет\n", u.ID, u.Name, u.Age)
}

func createUser(reader *bufio.Reader) {
	fmt.Print("Введите имя: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Введите возраст: ")
	ageStr, _ := reader.ReadString('\n')
	age, _ := strconv.Atoi(strings.TrimSpace(ageStr))

	newUser := User{Name: name, Age: age}
	body, _ := json.Marshal(newUser)

	resp, err := doRequest("POST", "/users", body)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	resBody, err := handleResponse(resp)
	if err != nil {
		fmt.Println(err)
		return
	}
	var created User
	json.Unmarshal(resBody, &created)
	fmt.Printf("Успешно создан! ID: %d\n", created.ID)
}

func updateUser(reader *bufio.Reader) {
	fmt.Print("Введите ID для обновления: ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	fmt.Print("Новое имя: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Новый возраст: ")
	ageStr, _ := reader.ReadString('\n')
	age, _ := strconv.Atoi(strings.TrimSpace(ageStr))

	updatedUser := User{Name: name, Age: age}
	body, _ := json.Marshal(updatedUser)

	resp, err := doRequest("PUT", "/users/"+idStr, body)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	_, err = handleResponse(resp)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Успешно обновлено!")
}

func deleteUser(reader *bufio.Reader) {
	fmt.Print("Введите ID для удаления: ")
	idStr, _ := reader.ReadString('\n')
	idStr = strings.TrimSpace(idStr)

	resp, err := doRequest("DELETE", "/users/"+idStr, nil)
	if err != nil {
		fmt.Println("Ошибка запроса:", err)
		return
	}
	_, err = handleResponse(resp)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Успешно удалено!")
}

func login(reader *bufio.Reader) {
	fmt.Print("Введите логин: ")
	_, _ = reader.ReadString('\n')
	token = "my-secret-token-12345"
	fmt.Println("Вы успешно вошли! Токен сохранен.")
}
