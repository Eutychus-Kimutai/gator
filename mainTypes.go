package main

import (
	"errors"
	"fmt"

	"github.com/Eutychus-Kimutai/gator/internal"
	"github.com/Eutychus-Kimutai/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *internal.Config
}

type command struct {
	Name string
	Args []string
}

type commands struct {
	Cmd map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	val, ok := c.Cmd[cmd.Name]
	if !ok {
		return errors.New("Unknown command")
	}
	err := val(s, cmd)
	if err != nil {
		return fmt.Errorf("error running %s: %w", cmd.Name, err)
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.Cmd[name] = f
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type Feeds struct {
	Name     string
	URL      string
	UserName string
}
