package main

import "fmt"

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("error login has no username")
	}

	err := s.configPointer.SetUser(cmd.args[0])
	if err != nil {
		return fmt.Errorf("error setting username: %w\n", err)
	}

	fmt.Println("username has been set")
	return nil
}