package main

import (
	"context"
	"fmt"
	"time"

	"github.com/emrebaba-ui/aggregator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("error login has no username")
	}

	username := cmd.args[0]
	if _, err := s.db.GetUser(context.Background(), username); err != nil {
		return fmt.Errorf("%s does not exits in the database\n", username)
	}

	err := s.configPointer.SetUser(username)
	if err != nil {
		return fmt.Errorf("error setting username: %w\n", err)
	}

	fmt.Printf("%s has been set(login)\n", username)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("register must have 1 username but has %d\n", len(cmd.args))
	}
	username := cmd.args[0]

	var newEntry database.CreateUserParams
	newEntry.Name = username
	newEntry.ID = uuid.New()
	newEntry.CreatedAt = time.Now()
	newEntry.UpdatedAt = newEntry.CreatedAt

	user, err := s.db.CreateUser(context.Background(), newEntry)
	if err != nil {
		return fmt.Errorf("error creating new user: %w\n", err)
	} else {
		fmt.Printf("%+v\n", user)
	}

	err = s.configPointer.SetUser(username)
	if err != nil {
		return fmt.Errorf("error setting the username: %w\n", err)
	} else {
		fmt.Printf("%s has been set", username)
	}

	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("reset has been failed: %w\n", err)
	} else {
		fmt.Println("reset was successful")
	}
	return nil
}

func handlerGetUsers(s *state, cmd command) error {
	userList, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error getting all users: %w\n", err)
	}

	currentUser := s.configPointer.CurrentUserName
	for _, user := range userList {
		if user.Name == currentUser {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	var url string
	if len(cmd.args) == 1 {
		url = cmd.args[0]
	} else {
		url = "https://www.wagslane.dev/index.xml"
		// return fmt.Errorf("agg must have 1 url but has %d", len(cmd.args))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	feed, err := fetchFeed(ctx, url)
	if err != nil {
		return fmt.Errorf("error getting feed: %w\n", err)
	}

	fmt.Printf("%+v\n", feed)

	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) != 2 {
		return fmt.Errorf("addfeed must have 2 args but has %d\n", len(cmd.args))
	}

	feedName := cmd.args[0]
	feedUrl := cmd.args[1]
	currentUser := s.configPointer.CurrentUserName
	userDb, err := s.db.GetUser(context.Background(), currentUser)
	if err != nil {
		return fmt.Errorf("error getting user from db: %w\n", err)
	}

	feed := database.PushFeedParams{
		ID:        uuid.New(),
		UserID:    userDb.ID,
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
		UserID:		userDb.ID,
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

func handlerFollow(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("follow must have 1 argument but has %d\n", len(cmd.args))
	}
	url := cmd.args[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error getting feeds: %w\n", err)
	}

	currentUser := s.configPointer.CurrentUserName
	userDb, err := s.db.GetUser(context.Background(), currentUser)
	if err != nil {
		return fmt.Errorf("error getting user db: %w\n", err)
	}
	userId := userDb.ID

	
	var arg database.CreateFeedFollowParams
	arg.UserID = userId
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

func handlerFollowing(s *state, cmd command) error {
	currentUser := s.configPointer.CurrentUserName

	userDb, err := s.db.GetUser(context.Background(), currentUser)
	if err != nil {
		return fmt.Errorf("error getting user db: %w\n", err)
	}

	rows, err := s.db.GetFeedFollowsForUser(context.Background(), userDb.ID)
	if err != nil {
		return fmt.Errorf("error getting feed follows for user: %w\n", err)
	}

	fmt.Printf("all feeds for %s: ", currentUser)
	for i, row := range rows {
		if i != 0 {
			fmt.Print(", ")
		}
		fmt.Print(row.FeedName)
	}
	fmt.Println()
	return nil
}
