package main

import (
	"context"
	"fmt"

	"github.com/emrebaba-ui/aggregator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.configPointer.CurrentUserName)
		if err != nil {
			return fmt.Errorf("error getting user-db: %w\n", err)
		}
		return handler(s, cmd, user)
	}
}