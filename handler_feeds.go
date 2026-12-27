package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jndaf31/gator-rss/internal/database"
)

func handlerAddfeed(s *state, cmd command) error {
	usr, err := s.db.GetUser(context.Background(), s.configPtr.CurrentUserName)
	if err != nil {
		return err
	}

	if len(cmd.args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>\n", cmd.name)
	}

	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    usr.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	fmt.Printf("%s just created a feed:\n", usr.Name)
	printFeed(feed, usr)

	err = handlerFollow(s, command{"follow", []string{cmd.args[1]}})
	if err != nil {
		return err
	}

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feedsRow, err := s.db.Feeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get feeds: %w", err)
	}

	if len(feedsRow) == 0 {
		fmt.Printf("No feeds found.\n")
		return nil
	}

	for _, f := range feedsRow {
		fmt.Printf("* Name: %s\n", f.FeedName)
		fmt.Printf("* URL: %s\n", f.Url)
		fmt.Printf("* Created by: %s\n\n", f.UserName)
	}
	return nil
}

func printFeed(f database.Feed, u database.User) {
	fmt.Printf("* ID: %v\n", f.ID)
	fmt.Printf("* Name: %v\n", f.Name)
	fmt.Printf("* URL: %v\n", f.Url)
	fmt.Printf("* Created by: %v\n", u.Name)
}
