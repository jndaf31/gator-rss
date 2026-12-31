package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jndaf31/gator-rss/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <time-interval>\n", cmd.name)
	}
	reqTime, err := time.ParseDuration(cmd.args[0])

	if err != nil {
		return fmt.Errorf("invalid time duration: %w\n", err)
	}
	fmt.Printf("Collecting feeds every %s\n", reqTime.String())

	ticker := time.NewTicker(reqTime)

	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return fmt.Errorf("couldn't scrape feed: %w\n", err)
		}
	}
}
func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get next feed to fetch: %w", err)
	}

	markFetched := database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{
			Time:  time.Now(),
			Valid: true,
		},
		UpdatedAt: time.Now(),
		ID:        feed.ID,
	}

	err = s.db.MarkFeedFetched(context.Background(), markFetched)
	if err != nil {
		return fmt.Errorf("couldn't mark feed as fetched: %w", err)
	}

	feedContent, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("couldn't fetch feed: %w", err)
	}

	fmt.Printf("Fetched feed: %s\nTitles:\n", feed.Name)
	for _, i := range feedContent.Channel.Item {
		fmt.Printf("* %s\n", i.Title)
	}
	return nil
}
