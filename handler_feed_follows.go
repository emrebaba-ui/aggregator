package main

import (
	"context"
	"fmt"
	"time"

	"github.com/emrebaba-ui/aggregator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("follow must have 1 argument but has %d\n", len(cmd.args))
	}
	url := cmd.args[0]
	
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error getting feeds: %w\n", err)
	}

	var arg database.CreateFeedFollowParams
	arg.UserID = user.ID
	arg.FeedID = feed.ID
	arg.CreatedAt = time.Now()
	arg.UpdatedAt = arg.CreatedAt
	arg.ID = uuid.New()
	newRow, err := s.db.CreateFeedFollow(context.Background(), arg)
	if err != nil {
		return fmt.Errorf("error storing new feed-follow: %w", err)
	}
	fmt.Printf("Name: %s - User: %s feed-follow created\n", newRow.FeedName, newRow.UserName)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	rows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("error getting feed follows for user: %w\n", err)
	}

	fmt.Printf("all feeds for %s: ", user.Name)
	for i, row := range rows {
		if i != 0 {
			fmt.Print(", ")
		}
		fmt.Print(row.FeedName)
	}
	fmt.Println()
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("unfollow needs 1 argument but has %d\n", len(cmd.args))
	}
	url := cmd.args[0]
	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error getting feed by url: %w\n", err)
	}
	
	arg := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	err = s.db.DeleteFeedFollow(context.Background(), arg)
	if err != nil {
		return fmt.Errorf("error deleting feed-follow: %w\n", err)
	}
	
	fmt.Println("feed-follow deleted for:")
	fmt.Printf("%+v\n", arg)
	return nil
}