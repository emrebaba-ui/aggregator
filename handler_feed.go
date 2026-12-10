package main

import (
	"context"
	"fmt"
	"time"

	"github.com/emrebaba-ui/aggregator/internal/database"
	"github.com/google/uuid"
)



func handlerAgg(s *state, cmd command) error {
	var timeArg string
	if len(cmd.args) == 1 {
		timeArg = cmd.args[0]
	} else {
		return fmt.Errorf("agg must have 1 arg but has %d", len(cmd.args))
	}

	timeBetweenReqs, err := time.ParseDuration(timeArg)
	if err != nil {
		return fmt.Errorf("error parsing the time from the first arg: %w\n", err)
	}

	fmt.Println("Collecting feeds every ", cmd.args[0])
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return fmt.Errorf("error scraping feed: %w\n", err)
		}
	}

	return nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("addfeed must have 2 args but has %d\n", len(cmd.args))
	}

	feedName := cmd.args[0]
	feedUrl := cmd.args[1]

	feed := database.PushFeedParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		Name:      feedName,
		Url:       feedUrl,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	feedPushed, err := s.db.PushFeed(context.Background(), feed)
	if err != nil {
		return fmt.Errorf("error pushing the feed: %w\n", err)
	}
	fmt.Printf("%+v\n", feedPushed)

	arg := database.CreateFeedFollowParams{
		ID:			uuid.New(),
		CreatedAt:	time.Now(),
		UpdatedAt:	time.Now(),
		UserID:		user.ID,
		FeedID:		feed.ID,
	}
	_, err = s.db.CreateFeedFollow(context.Background(), arg)
	if err != nil {
		return fmt.Errorf("error creating the follow-feed: %w\n", err)
	}
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	items, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error getting feeds from db: %w\n", err)
	}
	
	for i, item := range items {
		creatorId := item.UserID
		creator, err := s.db.GetUserById(context.Background(), creatorId)
		if err != nil {
			return fmt.Errorf("error getting user by the ID: %w\n", err)
		}
		fmt.Print(i + 1, ". ")
		fmt.Println("owner: ", creator.Name)
		fmt.Println("feed name: ", item.Name)
		fmt.Println("feed URL: ", item.Url)
	}
	return nil
}
