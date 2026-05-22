package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/sina96/gator-blog-aggregator/internal/app"
	"github.com/sina96/gator-blog-aggregator/internal/database"
	"github.com/sina96/gator-blog-aggregator/internal/rss"
)

func handlerAggregate(state *app.State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("expected 1 argument, got %d", len(cmd.Args))
	}

	timeBetweenReqs := cmd.Args[0]
	fmt.Printf("Collecting feeds every %s\n", timeBetweenReqs)

	duration, err := time.ParseDuration(timeBetweenReqs)
	if err != nil {
		return err
	}

	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		if err := scrapeFeeds(state); err != nil {
			return err
		}
	}
}

func scrapeFeeds(state *app.State) error {
	feedToFetch, err := state.DB.GetNextFeedToFetch(context.Background())
	if err != nil {
		return err
	}

	err = state.DB.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
		ID:            feedToFetch.ID,
	})
	if err != nil {
		return err
	}

	feed, err := rss.FetchFeed(context.Background(), feedToFetch.Url)
	if err != nil {
		return err
	}

	for i := range feed.Channel.Item {
		publishedAt, err := rss.ParsePublishedAt(feed.Channel.Item[i].PubDate)
		if err != nil {
			fmt.Println("could not parse published_at:", err)
			continue
		}

		post, err := state.DB.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			Title:       sql.NullString{String: feed.Channel.Item[i].Title, Valid: feed.Channel.Item[i].Title != ""},
			Url:         sql.NullString{String: feed.Channel.Item[i].Link, Valid: feed.Channel.Item[i].Link != ""},
			Description: sql.NullString{String: feed.Channel.Item[i].Description, Valid: feed.Channel.Item[i].Description != ""},
			PublishedAt: publishedAt,
			FeedID:      feedToFetch.ID,
		})
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				continue
			}

			fmt.Println("create post error:", err)
			continue
		}

		fmt.Println("created post", post.ID)
	}

	fmt.Println("created", len(feed.Channel.Item), "posts")
	return nil
}
