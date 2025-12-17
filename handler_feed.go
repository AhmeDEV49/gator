package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/ahmedev49/blog-aggregator/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		Name:      sql.NullString{String: name, Valid: true},
		Url:       sql.NullString{String: url, Valid: true},
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
		CreatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
	})

	if err != nil {
		return err
	}

	fmt.Println("Feed created successfully:")
	printFeed(feed)
	fmt.Println()
	fmt.Println("=====================================")

	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Println("Name :", feed.Name.String)
		fmt.Println("URL : ", feed.Url.String)
		fmt.Println("User : ", feed.Name_2.String)
	}

	return nil
}

func printFeed(feed database.Feed) {
	fmt.Printf("* ID:            %s\n", feed.ID)
	fmt.Printf("* Created:       %v\n", feed.CreatedAt.Time)
	fmt.Printf("* Updated:       %v\n", feed.UpdatedAt.Time)
	fmt.Printf("* Name:          %s\n", feed.Name.String)
	fmt.Printf("* URL:           %s\n", feed.Url.String)
	fmt.Printf("* UserID:        %s\n", feed.UserID.UUID)
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}

	url := cmd.Args[0]

	feed, err := s.db.FindFeedByUrl(context.Background(), sql.NullString{String: url, Valid: true})

	if err != nil {
		return fmt.Errorf("couldn't find feed: %w", err)
	}

	follow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    uuid.NullUUID{UUID: user.ID, Valid: true},
		FeedID:    uuid.NullUUID{UUID: feed.ID, Valid: true},
		CreatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
		UpdatedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
	})

	if err != nil {
		return err
	}

	fmt.Printf("Feed : %s, Current user : %s\n", follow.Name_2, follow.Name)

	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), uuid.NullUUID{UUID: user.ID, Valid: true})

	if err != nil {
		return fmt.Errorf("couldn't find feed follows : %w", err)
	}

	for _, feed := range feeds {
		fmt.Println(feed.Name_2)
	}

	return nil
}

func handlerUnFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %s <url>", cmd.Name)
	}

	url := cmd.Args[0]

	feed, err := s.db.FindFeedByUrl(context.Background(), sql.NullString{String: url, Valid: true})

	if err != nil {
		return fmt.Errorf("feed url %s not found : %s", url, err)
	}

	_, err = s.db.DeleteUserFeedFollow(context.Background(), database.DeleteUserFeedFollowParams{
		UserID: uuid.NullUUID{UUID: user.ID, Valid: true},
		FeedID: uuid.NullUUID{UUID: feed.ID, Valid: true},
	})

	if err != nil {
		return err
	}

	return nil
}

func scrapeFeeds(s *state) error {
	fmt.Println("Fetching next feed...")
	fetch, err := s.db.GetNextFeedToFetch(context.Background())

	if err != nil {
		fmt.Println("Error fetching next feed:", err)
		return err
	}
	fmt.Println("Got feed:", fetch.Name.String)

	feed, err := s.db.MarkFeedsFetched(context.Background(), fetch.ID)

	if err != nil {
		return err
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url.String)

	if err != nil {
		return err
	}

	for _, item := range rssFeed.Channel.Item {
		// Try multiple date formats since RSS feeds can use different formats
		var pubTime time.Time
		var errTime error
		dateFormats := []string{
			time.RFC1123Z,
			time.RFC1123,
			time.RFC822Z,
			time.RFC822,
		}

		for _, format := range dateFormats {
			pubTime, errTime = time.Parse(format, item.PubDate)
			if errTime == nil {
				break
			}
		}

		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			Title:       sql.NullString{String: item.Title, Valid: true},
			Url:         sql.NullString{String: item.Link, Valid: true},
			Description: sql.NullString{String: item.Description, Valid: true},
			PublishedAt: sql.NullTime{Time: pubTime, Valid: errTime == nil},
			FeedID:      uuid.NullUUID{UUID: feed.ID, Valid: true},
			CreatedAt:   sql.NullTime{Time: time.Now(), Valid: true},
			UpdatedAt:   sql.NullTime{Time: time.Now(), Valid: true},
		})

		if err != nil {
			// Ignore "no rows" error - it means the post already exists (ON CONFLICT DO NOTHING)
			if err == sql.ErrNoRows {
				continue
			}
			// Log other errors but continue processing
			fmt.Printf("Error creating post %s: %v\n", item.Link, err)
		}

	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int

	if len(cmd.Args) < 1 {
		limit = 2
	} else {
		var err error
		limit, err = strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("err : %s", err)
		}
	}

	userPosts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: uuid.NullUUID{UUID: user.ID, Valid: true},
		Limit:  int32(limit),
	})
	if err != nil {
		return err
	}

	for _, post := range userPosts {
		fmt.Println(post.Url.String)
		fmt.Println(post.PublishedAt.Time)
		fmt.Println(post.Title.String)
		fmt.Println(post.Description.String)
	}

	return nil
}
