package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}
type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {

	read := bytes.NewReader(*new([]byte))
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, read)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")

	c := new(http.Client)
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	xmlData := new(RSSFeed)
	err = xml.Unmarshal(body, xmlData)
	if err != nil {
		return nil, err
	}
	xmlData.Channel.Title = html.UnescapeString(xmlData.Channel.Title)
	xmlData.Channel.Description = html.UnescapeString(xmlData.Channel.Description)
	for _, it := range xmlData.Channel.Item {
		it.Title = html.UnescapeString(it.Title)
		it.Description = html.UnescapeString(it.Description)
	}
	return xmlData, nil
}
