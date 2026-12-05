package main

import (
	"fmt"
	"os"
	"github.com/emrebaba-ui/aggregator/internal/config"
)

type state struct {
	configPointer	*config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	s := state {
		configPointer: &cfg,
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

	cmds.register(cmd.name, handlerLogin)

	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
