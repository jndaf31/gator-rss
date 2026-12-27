package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jndaf31/gator-rss/internal/database"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <username>", cmd.name)
	}

	newUser := database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
	}

	usr, err := s.db.CreateUser(context.Background(), newUser)
	if err != nil {
		return fmt.Errorf("couldn't create user: %w", err)
	}

	fmt.Printf("User created:\n")
	printUser(usr)

	err = s.configPtr.SetUser(usr.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("CurrentUserName has been set to '%v'\n", usr.Name)

	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <username>", cmd.name)
	}

	usr, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	err = s.configPtr.SetUser(usr.Name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("CurrentUserName has been set to '%v'\n", usr.Name)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.Reset(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't reset users: %w", err)
	}

	fmt.Printf("Users table reset\n")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list users: %w", err)
	}

	for _, u := range users {
		if u.Name == s.configPtr.CurrentUserName {
			fmt.Printf("* %v (current)\n", u.Name)
		} else {
			fmt.Printf("* %v\n", u.Name)
		}
	}

	return nil
}

func printUser(u database.User) {
	fmt.Printf("* ID: %v\n", u.ID)
	fmt.Printf("* Name: %v\n", u.Name)
}
