package rss

import (
	"fmt"
	"net/http"
	"news-aggregator/pkg/storage"
	"time"

	"github.com/mmcdole/gofeed"
)

func Parse(url string, period int, posts chan<- storage.Post, errs chan<- error) {
	fp := gofeed.NewParser()
	client := &http.Client{Timeout: 30 * time.Second}

	for {
		// Используем анонимную функцию внутри цикла, чтобы удобно выходить через return
		func() {
			req, err := http.NewRequest("GET", url, nil)
			if err != nil {
				errs <- err
				return
			}

			req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

			resp, err := client.Do(req)
			if err != nil {
				errs <- err
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				errs <- fmt.Errorf("HTTP error: %d for URL: %s", resp.StatusCode, url)
				return
			}

			feed, err := fp.Parse(resp.Body)
			if err != nil {
				errs <- fmt.Errorf("Parse error for %s: %v", url, err)
				return
			}

			for _, item := range feed.Items {
				p := storage.Post{
					Title:   item.Title,
					Content: item.Description,
					Link:    item.Link,
				}
				if item.PublishedParsed != nil {
					p.PubTime = item.PublishedParsed.Unix()
				} else {
					p.PubTime = time.Now().Unix()
				}
				posts <- p
			}
		}()

		// Спим перед следующей итерацией
		time.Sleep(time.Minute * time.Duration(period))
	}
}
