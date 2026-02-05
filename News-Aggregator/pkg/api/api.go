// API приложения GoNews.
package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"news-aggregator/pkg/storage"

	"github.com/gorilla/mux"
)

// API представляет собой веб-интерфейс приложения.
type API struct {
	db *storage.Storage
	r  *mux.Router
}

// New создает новый экземпляр API.
func New(db *storage.Storage) *API {
	a := API{db: db, r: mux.NewRouter()}
	a.endpoints()
	return &a
}

// Router возвращает настроенный роутер для использования в ListenAndServe.
func (api *API) Router() *mux.Router {
	return api.r
}

// endpoints настраивает маршруты API и раздачу статических файлов.
func (api *API) endpoints() {
	// 1. Маршруты API (новости)
	// Важно: они должны быть объявлены ДО раздачи статики
	api.r.HandleFunc("/news/{n:[0-9]+}", api.posts).Methods(http.MethodGet, http.MethodOptions)
	api.r.HandleFunc("/news", api.posts).Methods(http.MethodGet, http.MethodOptions)

	// 2. Главная страница
	api.r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./webapp/index.html")
	})

	// 3. Раздача всей папки webapp (js, css, favicon и т.д.)
	// FileServer автоматически ищет файлы в подпапках js/ и css/
	api.r.PathPrefix("/").Handler(http.FileServer(http.Dir("./webapp")))
}

// posts возвращает список последних новостей в формате JSON.
func (api *API) posts(w http.ResponseWriter, r *http.Request) {
	// Настройка заголовков для работы с фронтендом
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Обработка предварительного запроса (Preflight)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Получаем количество новостей из параметров пути
	vars := mux.Vars(r)
	nStr := vars["n"]

	// Если n не указано, News(0) внутри storage вернет 10 по умолчанию
	n, _ := strconv.Atoi(nStr)

	// Получаем данные из БД
	news, err := api.db.News(n)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Кодируем результат в JSON
	json.NewEncoder(w).Encode(news)
}
