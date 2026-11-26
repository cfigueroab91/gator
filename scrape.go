package main

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"time"

	"github.com/cfigueroab91/gator/internal/database"
	"github.com/google/uuid"
)

func scrapeFeeds(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Printf("no se pudo obtener el siguiente feed: %v", err)
		return
	}

	if err := s.db.MarkFeedFetched(context.Background(), feed.ID); err != nil {
		log.Printf("no se pudo marcar el feed %s como obtenido: %v", feed.Name, err)
		return
	}

	feedData, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		log.Printf("no se pudo obtener el feed %s: %v", feed.Name, err)
		return
	}

	saved := 0
	for _, item := range feedData.Channel.Item {
		now := time.Now()
		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       item.Title,
			Url:         item.Link,
			Description: toNullString(item.Description),
			PublishedAt: parsePublishedAt(item.PubDate),
			FeedID:      feed.ID,
		})
		if err != nil {
			// Los duplicados son normales: se ignoran
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			log.Printf("no se pudo guardar el post %q: %v", item.Title, err)
			continue
		}
		saved++
	}

	log.Printf("Feed %s: %d posts nuevos de %d", feed.Name, saved, len(feedData.Channel.Item))
}

func toNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func parsePublishedAt(s string) sql.NullTime {
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC3339,
		time.RFC822Z,
		time.RFC822,
		"Mon, 2 Jan 2006 15:04:05 -0700",
		"Mon, 2 Jan 2006 15:04:05 MST",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	s = strings.TrimSpace(s)
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{}
}
