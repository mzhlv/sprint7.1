package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCafeWhenOk — из теории прошлого урока: проверяем, что валидные запросы обрабатываются успешно.
func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?city=moscow",
		"/cafe?city=tula&count=2",
		"/cafe?city=moscow&search=ложка",
	}

	for _, u := range requests {
		req := httptest.NewRequest(http.MethodGet, u, nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		// Проверяем успешность обработки
		require.Equal(t, http.StatusOK, rr.Code, "request URL: %s", u)

		// Удаляем лишний перевод строки (на будущее)
		_ = strings.TrimSpace(rr.Body.String())
	}
}

// TestCafeNegative — из самостоятельной работы прошлого урока: проверяем негативные кейсы.
func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe",                       // нет параметра city
		"/cafe?city=unknown",          // неизвестный город
		"/cafe?city=moscow&count=abc", // некорректный count
	}

	for _, u := range requests {
		req := httptest.NewRequest(http.MethodGet, u, nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code, "expected 400 for URL: %s", u)
	}
}

// TestCafeCount — проверяет работу параметра ?count=
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	total := len(cafeList["moscow"])

	type tc struct {
		count int
		want  int
	}
	requests := []tc{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(total, 100)},
	}

	for _, c := range requests {
		u := fmt.Sprintf("/cafe?city=moscow&count=%d", c.count)
		req := httptest.NewRequest(http.MethodGet, u, nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		// Проверяем успешность ответа
		require.Equal(t, http.StatusOK, rr.Code, "request URL: %s", u)

		// Удаляем лишний перевод строки
		body := strings.TrimSpace(rr.Body.String())

		// Не делаем Split для пустой строки
		got := 0
		if body != "" {
			got = len(strings.Split(body, ","))
		}
		assert.Equal(t, c.want, got, "count=%d, body=%q", c.count, body)
	}
}

// TestCafeSearch — проверяет работу параметра ?search= (регистронезависимый поиск)
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	type tc struct {
		search    string
		wantCount int
	}
	requests := []tc{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, c := range requests {
		q := url.QueryEscape(c.search)
		u := fmt.Sprintf("/cafe?city=moscow&search=%s", q)

		req := httptest.NewRequest(http.MethodGet, u, nil)
		rr := httptest.NewRecorder()

		handler.ServeHTTP(rr, req)

		// Проверяем успешность ответа
		require.Equal(t, http.StatusOK, rr.Code, "request URL: %s", u)

		// Удаляем лишний перевод строки
		body := strings.TrimSpace(rr.Body.String())

		// Для 0 результатов тело должно быть пустым — Split не вызываем
		if c.wantCount == 0 {
			assert.Equal(t, "", body, "expected empty body for search=%q", c.search)
			continue
		}

		parts := strings.Split(body, ",")
		assert.Equal(t, c.wantCount, len(parts), "search=%q, body=%q", c.search, body)

		needle := strings.ToLower(c.search)
		for _, name := range parts {
			assert.Contains(t, strings.ToLower(name), needle, "search=%q must be contained in %q", c.search, name)
		}
	}
}

// вспомогательная функция min
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
