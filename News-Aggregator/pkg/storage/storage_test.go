package storage

import "testing"

func TestNew(t *testing.T) {
	_, err := New("wrong_connection_string")
	if err == nil {
		t.Error("Ожидалась ошибка при неверной строке подключения")
	}
}
