package main

import (
	"encoding/json"
	"log"
	"news-aggregator/pkg/rss"
	"news-aggregator/pkg/storage"
	"os"
)

// 1. СТРУКТУРА КОНФИГА (Оставляем один раз)
type Config struct {
	RSS           []string `json:"rss"`
	RequestPeriod int      `json:"request_period"`
}

// 2. ФУНКЦИЯ ЗАГРУЗКИ (Оставляем один раз)
func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	err = json.Unmarshal(file, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func main() {
	// 3. Загружаем настройки
	cfg, err := LoadConfig("config.json")
	if err != nil {
		log.Fatal("Ошибка загрузки конфига:", err)
	}

	// 4. Подключаемся к базе данных
	// Убедитесь, что пароль и имя БД верны
	connStr := "user=postgres password=2808 dbname=news_db sslmode=disable"
	db, err := storage.New(connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}

	// 5. Каналы для связи
	postsChan := make(chan storage.Post)
	errsChan := make(chan error)

	// 6. Запуск парсинга
	for _, url := range cfg.RSS {
		// Передаем период в секундах
		go rss.Parse(url, cfg.RequestPeriod, postsChan, errsChan)
	}

	// 7. Приемник новостей в БД
	go func() {
		for post := range postsChan {
			err := db.StorePost(post)
			if err != nil {
				// Если новость уже есть (дубликат по ссылке),
				// БД должна возвращать ошибку, просто игнорируем её или логируем
				log.Printf("Новость [%s] не сохранена: %v", post.Title, err)
			}
		}
	}()

	// 8. Вывод ошибок парсинга
	go func() {
		for err := range errsChan {
			log.Println("Ошибка парсинга:", err)
		}
	}()

	log.Println("Агрегатор запущен и собирает новости...")

	// Вместо цикла со Sleep лучше использовать пустой select
	select {}
}
