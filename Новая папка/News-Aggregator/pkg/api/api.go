package api

import (
	"encoding/json"
	"net/http"
	"news-aggregator/pkg/storage"
	"strconv"

	"github.com/gorilla/mux"
)

// API представляет собой сервер агрегатора
type API struct {
	db *storage.Storage
	r  *mux.Router
}

// New создает новый объект API
func New(db *storage.Storage) *API {
	a := API{
		db: db,
		r:  mux.NewRouter(),
	}
	a.endpoints()
	return &a
}

// Router возвращает маршрутизатор для запуска сервера
func (a *API) Router() *mux.Router {
	return a.r
}

// Регистрация методов API (Пункты 8 и 9 твоего ТЗ)
func (a *API) endpoints() {
	// Получить n последних новостей
	a.r.HandleFunc("/news/{n}", a.postsHandler).Methods(http.MethodGet, http.MethodOptions)

	// Раздача веб-приложения (Пункт 1 и твое доп. требование)
	// Важно: папка webapp должна лежать в корне проекта
	a.r.PathPrefix("/").Handler(http.StripPrefix("/", http.FileServer(http.Dir("./webapp"))))
}

// Обработчик для получения новостей
func (a *API) postsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*") // Разрешаем запросы из браузера

	// Получаем переменную {n} из пути запроса
	vars := mux.Vars(r)
	nStr := vars["n"]
	n, _ := strconv.Atoi(nStr)

	// Берем данные из БД
	posts, err := a.db.GetLastPosts(n)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Отправляем JSON клиенту
	json.NewEncoder(w).Encode(posts)
}
