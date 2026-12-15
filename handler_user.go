package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jndaf31/gator-rss/internal/database"
)

var login = command{
	name: "login",
	args: []string{"username"},
}

var register = command{
	name: "register",
	args: []string{"username"},
}

var reset = command{
	name: "reset",
	args: []string{},
}

var users = command{
	name: "users",
	args: []string{},
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != len(login.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(login.args), login.args)
	}

	usr, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.configPtr.SetUser(usr.Name)
	if err != nil {
		return err
	}
	fmt.Printf("CurrentUserName has been set to '%v'\n", usr.Name)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != len(register.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(register.args), register.args)
	}
	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}

	usr, err := s.db.CreateUser(context.Background(), newUser)
	if err != nil {
		return err
	}
	fmt.Printf("User created: %+v\n", usr)
	err = s.configPtr.SetUser(usr.Name)
	if err != nil {
		return err
	}
	fmt.Printf("CurrentUserName has been set to '%v'\n", usr.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) != len(reset.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(reset.args), reset.args)
	}

	err := s.db.Reset(context.Background())
	if err != nil {
		return err
	}
	fmt.Printf("Users table reset\n")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	if len(cmd.args) != len(reset.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(users.args), users.args)
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, u := range users {
		if u == s.configPtr.CurrentUserName {
			fmt.Println("*", u, "(current)")
		} else {
			fmt.Println("*", u)
		}

	}
	return nil
}
