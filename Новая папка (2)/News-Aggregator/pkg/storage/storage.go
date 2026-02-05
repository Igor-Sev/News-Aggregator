package storage

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib" // Драйвер для sql.Open
)

// Post - структура публикации (из твоего ТЗ)
type Post struct {
	ID      int    `json:"ID"`
	Title   string `json:"Title"`
	Content string `json:"Content"`
	PubTime int64  `json:"PubTime"`
	Link    string `json:"Link"`
}

// Storage - обертка над базой данных
type Storage struct {
	db *sql.DB
}

// New создает новое подключение к БД
func New(connstr string) (*Storage, error) {
	db, err := sql.Open("pgx", connstr)
	if err != nil {
		return nil, err
	}
	// Проверяем соединение
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

// StorePost сохраняет новость в БД
func (s *Storage) StorePost(p Post) error {
	_, err := s.db.Exec(`
		INSERT INTO posts (title, content, pub_time, link)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (link) DO NOTHING;`,
		p.Title, p.Content, p.PubTime, p.Link)
	return err
}

// GetLastPosts получает N последних новостей (для API)
func (s *Storage) GetLastPosts(n int) ([]Post, error) {
	rows, err := s.db.Query(`
		SELECT id, title, content, pub_time, link 
		FROM posts 
		ORDER BY pub_time DESC 
		LIMIT $1`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.PubTime, &p.Link)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}
