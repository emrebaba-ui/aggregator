package main

import "fmt"

type command struct {
	name	string
	args	[]string
}

type commands struct {
	cmdList map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if f, ok := c.cmdList[cmd.name]; !ok {
		return fmt.Errorf("error unknown command\n")
	} else {
		return f(s, cmd)
	}
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmdList[name] = f
}

