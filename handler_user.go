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
