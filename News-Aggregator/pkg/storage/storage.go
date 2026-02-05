// Пакет storage предоставляет инструменты для работы с базой данных PostgreSQL.
package storage

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
)

// Post - структура публикации.
type Post struct {
	ID      int    `json:"ID"`      // Было id
	Title   string `json:"Title"`   // Было title
	Content string `json:"Content"` // Было content
	PubTime int64  `json:"PubTime"` // Было pub_time
	Link    string `json:"Link"`    // Было link
}

// Storage - структура для работы с базой данных.
type Storage struct {
	pool *pgxpool.Pool
}

// New создает новое подключение к БД.
func New(connstr string) (*Storage, error) {
	if connstr == "" {
		// Если строка подключения не передана, используем значение по умолчанию
		connstr = "postgres://postgres:2808@localhost:5432/news_db"
	}
	pool, err := pgxpool.Connect(context.Background(), connstr)
	if err != nil {
		return nil, err
	}
	return &Storage{pool: pool}, nil
}

// StoreNews сохраняет массив постов в БД.
func (s *Storage) StoreNews(news []Post) error {
	for _, post := range news {
		_, err := s.pool.Exec(context.Background(), `
		INSERT INTO posts (title, content, pub_time, link)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (link) DO NOTHING`,
			post.Title, post.Content, post.PubTime, post.Link)
		if err != nil {
			return err
		}
	}
	return nil
}

// News возвращает последние N новостей из БД.
func (s *Storage) News(n int) ([]Post, error) {
	if n <= 0 {
		n = 10
	}
	rows, err := s.pool.Query(context.Background(), `
	SELECT id, title, content, pub_time, link FROM posts
	ORDER BY pub_time DESC LIMIT $1`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var news []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.PubTime, &p.Link)
		if err != nil {
			return nil, err
		}
		news = append(news, p)
	}
	return news, nil
}
