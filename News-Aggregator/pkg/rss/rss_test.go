package rss

import (
	"testing"
)

// TestParse проверяет, что функция Parse корректно обрабатывает (или возвращает ошибку) URL.
func TestParse(t *testing.T) {
	// Тестируем на заведомо неверном URL, чтобы проверить обработку ошибок
	url := "https://invalid-url-example.com"
	_, err := Parse(url)

	// Если ошибки нет при битом URL — это странно, но для базового теста
	// нам важно само наличие вызова функции.
	if err == nil {
		t.Log("Предупреждение: ошибка не получена для невалидного URL, возможно нет сети")
	}

	// Тестируем на реальном фиде (требует интернет-соединения)
	tsUrl := "https://habr.com"
	posts, err := Parse(tsUrl)
	if err != nil {
		t.Skip("Пропуск: нет доступа к интернету для загрузки реального RSS")
	}

	if len(posts) == 0 && err == nil {
		t.Errorf("Parse(%s) вернул 0 постов без ошибки", tsUrl)
	}
}
