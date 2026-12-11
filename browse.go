package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/emrebaba-ui/aggregator/internal/database"
)



func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	var err error
	if len(cmd.args) > 0 {
		limit, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			fmt.Println("numeric arg is needed to browse, default limit is 2")
		}
	}

	arg := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:	int32(limit),
	}
	
	posts, err := s.db.GetPostsForUser(context.Background(), arg)
	if err != nil {
		return fmt.Errorf("error getting posts: %w", err)
	}

	for _, post := range posts{
		fmt.Printf("%+v\n", post)
	}
	
	return nil
}