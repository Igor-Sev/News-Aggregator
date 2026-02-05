package main

import (
	"log"
	"net/http"
	"news-aggregator/pkg/api"
	"news-aggregator/pkg/rss"
	"news-aggregator/pkg/storage"
	"time"
)

func main() {
	// 1. Инициализация БД
	db, err := storage.New("")
	if err != nil {
		log.Fatal("Ошибка БД:", err)
	}

	// 2. Загрузка конфига
	cfg, err := LoadConfig("./webapp/config.json")
	if err != nil {
		log.Fatal("Ошибка конфига:", err)
	}

	go func() {
		for {
			log.Println("Обновление новостей...")
			for _, url := range cfg.RSS {
				posts, err := rss.Parse(url)
				if err != nil {
					log.Printf("Ошибка парсинга [%s]: %v", url, err)
					continue
				}
				db.StoreNews(posts)
			}
			time.Sleep(time.Duration(cfg.RequestPeriod) * time.Minute)
		}
	}()

	server := api.New(db)

	log.Println("Сервер запущен на http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", server.Router()))
}
