package rss

import (
	"encoding/xml"
	"io"
	"net/http"
	"news-aggregator/pkg/storage"
	"strings"
	"time"

	strip "github.com/grokify/html-strip-tags-go"
)

type Feed struct {
	Channel Channel `xml:"channel"`
}

type Channel struct {
	Items []Item `xml:"item"`
}

type Item struct {
	Title       string `xml:"title"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Link        string `xml:"link"`
}

func Parse(url string) ([]storage.Post, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var f Feed
	if err := xml.Unmarshal(b, &f); err != nil {
		return nil, err
	}

	var data []storage.Post
	for _, item := range f.Channel.Items {
		var p storage.Post
		p.Title = item.Title
		p.Content = item.Description
		p.Link = item.Link
		p.PubTime = time.Now().Unix()
		data = append(data, p)
	}
	return data, nil
}

// fetchRSS — вспомогательная функция для одного цикла парсинга.
func fetchRSS(url string) ([]storage.Post, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var f Feed
	if err := xml.Unmarshal(b, &f); err != nil {
		return nil, err
	}

	var data []storage.Post
	for _, item := range f.Channel.Items {
		var p storage.Post
		p.Title = item.Title
		// Очистка от HTML-тегов (полезно для вывода в интерфейс)
		p.Content = strip.StripTags(item.Description)
		p.Content = strings.TrimSpace(p.Content)
		p.Link = item.Link

		// Обработка даты
		pubDate := strings.ReplaceAll(item.PubDate, ",", "")
		t, err := time.Parse(time.RFC1123, pubDate)
		if err != nil {
			// Запасной вариант парсинга даты
			t, _ = time.Parse("Mon 2 Jan 2006 15:04:05 -0700", pubDate)
		}
		p.PubTime = t.Unix()

		// Если дата не распарсилась, ставим текущее время
		if p.PubTime <= 0 {
			p.PubTime = time.Now().Unix()
		}

		data = append(data, p)
	}
	return data, nil
}
