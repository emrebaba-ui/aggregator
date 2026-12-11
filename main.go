package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/emrebaba-ui/aggregator/internal/config"
	"github.com/emrebaba-ui/aggregator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	configPointer *config.Config
	db            *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	dbUrl := cfg.DbUrl
	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		fmt.Println("error getting the database url")
		os.Exit(1)
	}

	s := state{
		configPointer: &cfg,
		db:            database.New(db),
	}

	cmds := commands{
		cmdList: make(map[string]func(*state, command) error),
	}

	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough arguments: a command name is required")
		os.Exit(1)
	}
	cmd := command{
		name: args[1],
		args: args[2:],
	}

	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
