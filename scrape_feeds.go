package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"
	"strings"
	"log"

	"github.com/emrebaba-ui/aggregator/internal/database"
	"github.com/google/uuid"
)

func scrapeFeeds(s *state) error {
	ctx := context.Background()
	nextFeed, err := s.db.GetNextFeedToFetch(ctx)
	if err != nil {
		return fmt.Errorf("error getting next feed: %w\n", err)
	}

	err = s.db.MarkFeedFetched(ctx, nextFeed.ID)
	if err != nil {
		return fmt.Errorf("error fetching the next feed: %w\n", err)
	}

	feed, err := fetchFeed(ctx, nextFeed.Url)
	if err != nil {
		return fmt.Errorf("error getting feed by url: %w\n", err)
	}

	for _, item := range feed.Channel.Item {
		nulldesc := sql.NullString{String: item.Description, Valid: item.Description != "",}
		date, err := time.Parse(time.RFC822, item.PubDate)
		nulldate := sql.NullTime{Time: date, Valid: true,}
		if err != nil {
			nulldate.Valid = false
		}
		arg := database.CreatePostParams{
			ID:			uuid.New(),
			CreatedAt:		time.Now(),
			UpdatedAt:		time.Now(),
			Title:			item.Title,
			Url:			item.Link,
			Description:	nulldesc,
			PublishedAt:	nulldate,
			FeedID:			nextFeed.ID,
		}
		_, err = s.db.CreatePost(ctx, arg)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique constraint") {
				continue
			}
			log.Printf("Couldn't create post: %v", err)
			continue
			}
		}

	return nil
	}
