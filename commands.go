package main

import (
	"errors"
)

type command struct {
	name string
	args []string
}

type commands struct {
	cmdMap map[string]func(*state, command) error
}

func (c commands) run(s *state, cmd command) error {
	commandFunction, ok := c.cmdMap[cmd.name]
	if !ok {
		return errors.New("No command found.")
	}
	err := commandFunction(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c commands) register(name string, f func(*state, command) error) {
	c.cmdMap[name] = f
}
