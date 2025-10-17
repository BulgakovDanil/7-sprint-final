package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

// TestCafeCount проверяет корректность запроса для разных значений count
func TestCafeCount(t *testing.T) {
	//Создаем слайс анонимных структур с тестовыми значениями
	requesrs := []struct {
		count int //Передаваемое значение count
		want  int //Ожидаймое количество кафе в ответе
	}{
		{0, 0},                         //Передаваемое 0, ожидаемое 0
		{1, 1},                         //Передаваемое 1, ожидаемое 1
		{100, len(cafeList["moscow"])}, //Передаваемое 100, ожидаймое минимум из общего количества кафе в городе
	}

	//Создаем HTTP handler для тестирования
	handler := http.HandlerFunc(mainHandle)

	//Проходимся по всем тестовым значениям
	for _, v := range requesrs {
		//Формируем URL запрос
		r := fmt.Sprintf("/cafe?count=%d&city=moscow", v.count)

		//Формируем запрос серверу
		req := httptest.NewRequest("GET", r, nil)

		//Возвращаем обьект с ответом сервера
		response := httptest.NewRecorder()

		//Выполняем запрос
		handler.ServeHTTP(response, req)

		//Проверяем, что запрос выполнился успешно
		require.Equal(t, http.StatusOK, response.Code)

		//Получаем тело ответа
		body := response.Body.String()

		//Обрабатываем случай пустого ответа
		if body == "" {

			//Проверяем, что при пустом теле получаем 0 элементов
			assert.Equal(t, v.want, 0)
		} else {

			//Удаляем лишний перевод строки
			trimBody := strings.TrimSpace(body)

			//Разделяем тело ответа на отдельные элементы по запятым
			slice := strings.Split(trimBody, ",")

			//Проверяем, что количество элементов соответствует ожидаемому
			assert.Equal(t, v.want, len(slice))
		}

	}

}

func TestCafeSearch(t *testing.T) {
	//Создаем слайс анонимных структур с тестовыми значениями
	requests := []struct {
		search    string //Передаваемое значение search
		wantCount int    //Ожидаймое количество кафе в ответе
	}{
		{"фасоль", 0}, //Передаваемое "фасоль", ожидаемое 0
		{"кофе", 2},   //Передаваемое "кофе", ожидаемое 2
		{"вилка", 1},  //Передаваемое "вилка", ожидаемое 1
	}

	//Создаем HTTP handler для тестирования
	handler := http.HandlerFunc(mainHandle)

	//Проходимся по всем тестовым значениям
	for _, v := range requests {
		//Формируем URL запрос
		r := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)

		//Формируем запрос серверу
		req := httptest.NewRequest("GET", r, nil)

		//Возвращаем обьект с ответом сервера
		response := httptest.NewRecorder()

		//Выполняем запрос
		handler.ServeHTTP(response, req)

		//Проверяем, что запрос выполнился успешно
		require.Equal(t, http.StatusOK, response.Code)

		//Получаем тело ответа
		body := response.Body.String()
		//Обрабатываем случай пустого ответа
		if body == "" {

			//Проверяем, что при пустом теле получаем 0 элементов
			assert.Equal(t, 0, v.wantCount)
			continue
		}

		//Удаляем лишний перевод строки
		trimBody := strings.TrimSpace(body)

		//Разделяем тело ответа на отдельные элементы по запятым
		slice := strings.Split(trimBody, ",")

		//Создаем счетчик для найденных совпадений
		var count int

		//Проверяем каждое кафе на наличие строки search
		for _, cafe := range slice {
			//Ищем строку без учета регистора
			if strings.Contains(strings.ToLower(cafe), strings.ToLower(v.search)) {
				count++
			}
		}
		//Проверяем, что количество найденных кафе соответствует ожидайемому
		assert.Equal(t, count, v.wantCount)
	}
}
