package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"time"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}
	name := cmd.Args[0]

	err := s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	_, err = s.db.FindUser(context.Background(), sql.NullString{String: name, Valid: true})

	if err != nil {
		fmt.Println("err :", err)
		os.Exit(1)
	}

	fmt.Println("User switched successfully!")
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())

	if err != nil {
		os.Exit(1)
	}

	fmt.Println("All users have been deleted")

	os.Exit(0)

	return err
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())

	if err != nil {
		return fmt.Errorf("err ", err)
	}

	for _, user := range users {
		if user.Name.String == s.cfg.CurrentUserName {
			fmt.Println("*", user.Name.String, "(current)")
		} else {
			fmt.Println("*", user.Name.String)
		}
	}

	return nil
}

func handleRss(s *state, cmd command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name>", cmd.Name)
	}

	timeBetweenRequests, _ := time.ParseDuration(cmd.Args[0])

	ticker := time.NewTicker(timeBetweenRequests)

	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			return err
		}
	}

	//feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	//
	//if err != nil {
	//	return err
	//}
	//
	//fmt.Println(feed)
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	httpRequest, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)

	if err != nil {
		return nil, fmt.Errorf("une erreur %s", err)
	}

	client := &http.Client{}

	httpRequest.Header.Set("User-Agent", "gator")

	res, err := client.Do(httpRequest)

	if err != nil {
		return nil, fmt.Errorf("une erreur %s", err)
	}

	defer res.Body.Close()

	bytesRes, err := io.ReadAll(res.Body)

	if err != nil {
		return nil, fmt.Errorf("une erreur %s", err)
	}

	rssData := RSSFeed{}

	err = xml.Unmarshal(bytesRes, &rssData)

	if err != nil {
		return nil, err
	}

	rssData.Channel.Title = html.UnescapeString(rssData.Channel.Title)
	rssData.Channel.Description = html.UnescapeString(rssData.Channel.Description)

	for i, item := range rssData.Channel.Item {
		rssData.Channel.Item[i].Title = html.UnescapeString(item.Title)
		rssData.Channel.Item[i].Description = html.UnescapeString(item.Description)
	}

	return &rssData, nil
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
