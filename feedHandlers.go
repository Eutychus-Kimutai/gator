package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Eutychus-Kimutai/gator/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	data := &RSSFeed{}

	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)

	if err != nil {
		return &RSSFeed{}, err
	}
	fmt.Print("Reg with context created")

	req.Header.Set("User-Agent", "gator")

	client := &http.Client{}

	res, err := client.Do(req)

	if err != nil {
		return &RSSFeed{}, err
	}

	defer res.Body.Close()
	rawData, err := io.ReadAll(res.Body)
	if err != nil {
		return &RSSFeed{}, err
	}
	if err := xml.Unmarshal((rawData), &data); err != nil {
		return &RSSFeed{}, err
	}
	data.Channel.Title = html.UnescapeString(data.Channel.Title)
	data.Channel.Description = html.UnescapeString(data.Channel.Description)
	for i := 0; i < len(data.Channel.Item); i++ {
		data.Channel.Item[i].Title = html.UnescapeString(data.Channel.Item[i].Title)
		data.Channel.Item[i].Description = html.UnescapeString(data.Channel.Item[i].Description)
	}
	return data, nil
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Error getting next feed: %w", err)
	}
	feed, err := fetchFeed(context.Background(), nextFeed.Url)
	if err != nil {
		return err
	}

	for i := 0; i < len(feed.Channel.Item); i++ {
		f := feed.Channel.Item[i]
		rawTime := f.PubDate
		layout := "Mon, 02 Jan 2006 15:04:05 -0700"

		parsedTime, err := time.Parse(layout, rawTime)
		if err != nil {
			return fmt.Errorf("error parsing time: %w", err)
		}

		sf, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       f.Title,
			Url:         f.Link,
			Description: sql.NullString{String: f.Description, Valid: true},
			PublishedAt: sql.NullTime{Time: parsedTime, Valid: true},
			FeedID:      nextFeed.ID,
		})
		// If the error is a unique violation, it means we've already seen this post, so we can skip it
		if err != nil {
			var pgErr *pq.Error
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				fmt.Printf("post %v already exists, skipping", sf.Title)
				continue
			}
			return fmt.Errorf("error creating post: %w", err)
		}

		fmt.Printf("post %v saved", sf.Title)
	}

	r, err := s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return fmt.Errorf("error marking feed: %w", err)
	}
	fmt.Printf("Feed %v marked successfully", r.Name)
	return nil
}
func aggFunc(s *state, cmd command) error {
	if len(cmd.Args) != 3 {
		return errors.New("Not enough arguments to call agg")
	}

	timeBetweeenReqs, err := time.ParseDuration(cmd.Args[2])
	if err != nil {
		return err
	}
	ticker := time.NewTicker(timeBetweeenReqs)
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			return err
		}
	}
}

func browseFeed(s *state, cmd command) error {
	if len(cmd.Args) != 3 {
		return errors.New("not enough arguments to call browse")
	}
	// check that the cmd.Args[2] is a valid number
	numPosts, err := strconv.Atoi(cmd.Args[2])
	if err != nil {
		return errors.New("invalid number argument")
	}
	posts, err := s.db.GetPosts(context.Background(), int32(numPosts))
	if err != nil {
		return err
	}
	for i := 0; i < len(posts); i++ {
		fmt.Printf("%v\n", posts[i].Title)
	}
	return nil
}

func addFeed(s *state, cmd command, user database.User) error {

	if len(cmd.Args) != 4 {
		return errors.New("not enough arguments passed")
	}

	userDetails, err := s.db.GetUser(context.Background(), user.UserName)
	if err != nil {
		return fmt.Errorf("error getting user details: %w", err)
	}
	feeds, err := s.db.AddFeed(context.Background(), database.AddFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[2],
		Url:       cmd.Args[3],
		UserID:    userDetails.ID,
	})
	if err != nil {
		return fmt.Errorf("error generating feeds: %w", err)
	}
	follow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    userDetails.ID,
		FeedID:    feeds.ID,
	})
	if err != nil {
		return err
	}
	fmt.Print(follow.FeedName)

	return nil
}

func getDBFeeds(s *state, cmd command) error {
	data, err := s.db.GetFeed(context.Background())
	if err != nil {
		return err
	}
	fmt.Println(data)
	return nil
}

func followFunc(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 3 {
		return errors.New("insufficient arguments to create follow")
	}
	userDetails, err := s.db.GetUser(context.Background(), user.UserName)
	if err != nil {
		return fmt.Errorf("Error getting user details for follow: %w", err)
	}

	feed, err := s.db.GetFeed(context.Background())
	if err != nil {
		return err
	}
	for i := 0; i < len(feed); i++ {
		if cmd.Args[2] == feed[i].Url {
			data, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
				ID:        uuid.New(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				UserID:    userDetails.ID,
				FeedID:    feed[i].ID,
			})
			if err != nil {
				return err
			}
			fmt.Println(data)
			return nil
		}
	}
	return nil
}

func followingFunc(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		return errors.New("not enough arguments to call following")
	}
	userDetails, err := s.db.GetUser(context.Background(), user.UserName)
	if err != nil {
		return fmt.Errorf("Error getting user details for follow: %w", err)
	}
	data, err := s.db.GetFeedFollowsForUser(context.Background(), userDetails.ID)
	if err != nil {
		return err
	}
	fmt.Println(data)
	return nil
}

func unfollowFunc(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 3 {
		return errors.New("not enough arguments to call unfollow")
	}
	userDetails, err := s.db.GetUser(context.Background(), user.UserName)
	if err != nil {
		return err
	}
	feed, err := s.db.GetFeed(context.Background())
	if err != nil {
		return err
	}
	for i := 0; i < len(feed); i++ {
		if cmd.Args[2] == feed[i].Url {
			err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
				UserID: userDetails.ID,
				FeedID: feed[i].ID,
			})
			if err != nil {
				return err
			}
			fmt.Println("Feed deleted successfully")
		}
	}
	return nil
}
