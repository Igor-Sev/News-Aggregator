package rss

import (
	"net/http"
	"news-aggregator/pkg/storage"
	"time"

	"github.com/mmcdole/gofeed"
)

func Parse(url string, period int, posts chan<- storage.Post, errs chan<- error) {
	ticker := time.NewTicker(time.Duration(period) * time.Second)

	// Бесконечный цикл парсинга
	for ; ; <-ticker.C {
		fp := gofeed.NewParser()

		// Настройка клиента для обхода блокировок (Habr, 3DNews и т.д.)
		client := &http.Client{Timeout: 15 * time.Second}
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

		resp, err := client.Do(req)
		if err != nil {
			errs <- err
			continue
		}

		feed, err := fp.Parse(resp.Body)
		resp.Body.Close()
		if err != nil {
			errs <- err
			continue
		}

		for _, item := range feed.Items {
			var pubDate int64
			if item.PublishedParsed != nil {
				pubDate = item.PublishedParsed.Unix()
			} else {
				pubDate = time.Now().Unix()
			}

			posts <- storage.Post{
				Title:   item.Title,
				Content: item.Description,
				PubDate: pubDate,
				Link:    item.Link,
			}
		}
	}
}
