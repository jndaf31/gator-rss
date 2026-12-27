package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jndaf31/gator-rss/internal/database"
)

func handlerFollow(s *state, cmd command) error {
	usr, err := s.db.GetUser(context.Background(), s.configPtr.CurrentUserName)
	if err != nil {
		return err
	}

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.name)
	}

	feed, err := s.db.GetFeed(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("couldn't get feed: %w", err)
	}

	newFollow := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    usr.ID,
		FeedID:    feed.ID,
	}
	flw, err := s.db.CreateFeedFollow(context.Background(), newFollow)
	if err != nil {
		return fmt.Errorf("couldn't follow feed: %w", err)
	}

	fmt.Printf("%v just followed %v!\n", flw.UserName, flw.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	usr, err := s.db.GetUser(context.Background(), s.configPtr.CurrentUserName)
	if err != nil {
		return err
	}

	if len(cmd.args) != 0 {
		return fmt.Errorf("usage: %s", cmd.name)
	}

	flwList, err := s.db.GetFeedFollowsForUser(context.Background(), usr.ID)
	if err != nil {
		return fmt.Errorf("couldn't get follows: %w", err)
	}

	if len(flwList) == 0 {
		fmt.Printf("No follows for user %s\n", usr.Name)
		return nil
	}

	fmt.Printf("%v follows:\n", usr.Name)
	for _, l := range flwList {
		fmt.Printf("* %s\n", l.FeedName)
	}

	return nil
}
