package main

import (
	"log"
	"net/http"                // ДОБАВИТЬ ЭТО
	"news-aggregator/pkg/api" // ДОБАВИТЬ ЭТО
	"news-aggregator/pkg/rss"
	"news-aggregator/pkg/storage"
)

func main() {
	// 1. Загружаем настройки из файла
	cfg, err := LoadConfig("config.json")
	if err != nil {
		log.Fatal("Ошибка загрузки конфига:", err)
	}

	// 2. Подключаемся к базе данных
	connStr := "user=postgres password=2808 dbname=news_db sslmode=disable"
	db, err := storage.New(connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	// 3. Создаем каналы для связи
	postsChan := make(chan storage.Post)
	errsChan := make(chan error)

	// 4. Запускаем горутины парсинга
	for _, url := range cfg.RSS {
		go rss.Parse(url, cfg.RequestPeriod, postsChan, errsChan)
	}

	// 5. Запускаем горутину-приемник
	go func() {
		for post := range postsChan {
			err := db.StorePost(post)
			if err != nil {
				log.Println("Ошибка сохранения в БД:", err)
			}
		}
	}()

	// 6. Горутина для вывода ошибок
	go func() {
		for err := range errsChan {
			log.Println("Ошибка парсинга:", err)
		}
	}()

	// --- ВОТ ЗДЕСЬ ИЗМЕНЕНИЯ ---

	// 7. Инициализируем API (передаем туда нашу базу данных)
	appAPI := api.New(db)

	log.Println("Сервер запущен на http://localhost:8080")

	// 8. Запускаем веб-сервер (вместо бесконечного цикла for)
	// ListenAndServe сам заблокирует выполнение main, чтобы программа не закрылась
	err = http.ListenAndServe(":8080", appAPI.Router())
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
