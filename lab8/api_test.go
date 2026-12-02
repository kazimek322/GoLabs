package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPostUserInvalidAge(t *testing.T) {
	// Отправляем возраст 200, сервер должен вернуть 400
	body := strings.NewReader(`{"name":"Тест", "age":200}`)
	req := httptest.NewRequest("POST", "/users", body)
	w := httptest.NewRecorder()

	handleUsers(w, req)

	if w.Code != 400 {
		t.Errorf("Ожидался код 400, получен %d", w.Code)
	}
}

func TestGetUserInvalidID(t *testing.T) {
	// Передаем строку вместо числа, сервер должен вернуть 400
	req := httptest.NewRequest("GET", "/users/abc", nil)
	w := httptest.NewRecorder()

	handleUserByID(w, req)

	if w.Code != 400 {
		t.Errorf("Ожидался код 400, получен %d", w.Code)
	}
}
