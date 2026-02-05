-- Схема таблицы для хранения новостей
CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    content TEXT,
    pub_time BIGINT NOT NULL,
    link TEXT UNIQUE NOT NULL
);
