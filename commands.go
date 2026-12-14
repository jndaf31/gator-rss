package main

import (
	"fmt"
)

type command struct {
	name string
	args []string
}

var login = command{
	name: "login",
	args: []string{"username"},
}

type commands struct {
	commandsList map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.commandsList[cmd.name]
	if ok {
		return f(s, cmd)
	}
	return fmt.Errorf("invalid command: '%q'", cmd.name)
}

func (c *commands) register(name string, f func(*state, command) error) {

	c.commandsList[name] = f

}
