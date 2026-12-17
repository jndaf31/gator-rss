package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jndaf31/gator-rss/internal/database"
)

var agg = command{
	name: "agg",
	args: []string{},
}
var addfeed = command{
	name: "addfeed",
	args: []string{"name", "url"},
}

var feeds = command{
	name: "feeds",
	args: []string{},
}

func getUserID(s *state) uuid.UUID {
	uid, _ := s.db.GetUser(context.Background(), s.configPtr.CurrentUserName)
	return uid.ID
}
func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != len(agg.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(agg.args), agg.args)
	}
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return err
	}
	fmt.Printf("%+v", feed)
	return nil
}

func handlerAddfeed(s *state, cmd command) error {
	if len(cmd.args) != len(addfeed.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(addfeed.args), addfeed.args)
	}

	newFeed := database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    getUserID(s),
	}
	feed, err := s.db.CreateFeed(context.Background(), newFeed)
	if err != nil {
		return err
	}
	fmt.Printf("%+v\n", feed)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	if len(cmd.args) != len(feeds.args) {
		return fmt.Errorf("expected %v arguments (%+v)", len(feeds.args), feeds.args)
	}
	feedsRow, err := s.db.Feeds(context.Background())
	if err != nil {
		return err
	}
	for _, f := range feedsRow {
		fmt.Printf("%+v\n", f)
	}
	return nil
}
