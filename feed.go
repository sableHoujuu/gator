package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"html"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sableHoujuu/blogAggregator/internal/database"
)

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	if feedURL == "" {
		log.Fatal("feedURL cannot be empty")
	}

	client := &http.Client{}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "gator")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	feed := RSSFeed{}
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, err
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i := 0; i < len(feed.Channel.Item); i++ {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	params := database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
		ID:            feed.ID,
	}

	err = s.db.MarkFeedFetched(context.Background(), params)
	if err != nil {
		return err
	}

	fetched_feed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return err
	}

	for i := range len(fetched_feed.Channel.Item) {

		var title sql.NullString
		if fetched_feed.Channel.Item[i].Title == "" {
			title = sql.NullString{
				String: "",
				Valid:  false,
			}
		} else {
			title = sql.NullString{
				String: fetched_feed.Channel.Item[i].Title,
				Valid:  true,
			}
		}

		var published sql.NullTime
		t, err := time.Parse(time.Layout, fetched_feed.Channel.Item[i].PubDate)
		if fetched_feed.Channel.Item[i].PubDate == "" || err != nil {
			published = sql.NullTime{
				Time:  time.Now(),
				Valid: false,
			}
		} else {
			published = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}

		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       title,
			Url:         fetched_feed.Channel.Item[i].Link,
			Description: fetched_feed.Channel.Item[i].Description,
			PublishedAt: published,
			FeedID:      feed.ID,
		}

		_, err = s.db.CreatePost(context.Background(), params)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			} else {
				log.Fatal(err)
			}
		}
	}

	return nil
}
