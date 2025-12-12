package main

import (
	"context"
	"fmt"
	"strings"
	"time"
	// "github.com/lib/pq"
	"database/sql" 
	"github.com/arey-dev/gator/internal/database"
)

func aggregate(s *State) error {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)

	if err != nil {
		return err
	}

	err = s.db.MarkFeedFetched(ctx, feed.ID)

	if err != nil {
		return err
	}

	rss, err := fetchFeed(ctx, feed.Url)

	if err != nil {
		return err
	}

	fmt.Printf("%v\n",rss.Channel.Title)
	for _, item := range rss.Channel.Item {

		var description sql.NullString
		trimmedDesc := strings.TrimSpace(item.Description)

		if trimmedDesc != "" {
			description = sql.NullString{String: trimmedDesc, Valid: true}
		} else {
			description = sql.NullString{String: trimmedDesc, Valid: false}
		}

    publishedAt, err := time.Parse(time.RFC1123Z, item.PubDate)
    
    if err != nil {
    	fmt.Printf("failed to parse date '%s': %w\n", item.PubDate, err)
    }
		
		// create post paraments 
		createPostParams := database.CreatePostParams{
			Title: item.Title,
			Url: item.Link,
			Description: description,
			PublishedAt: publishedAt,
			FeedID: feed.ID,
		}

		post, err := s.db.CreatePost(ctx, createPostParams);
		
		if err != nil {
			if !isUniqueViolation(err) {
				fmt.Println(err)
			}
		}

		fmt.Printf("Post Created: %s\n", post.Title)
	}

	return nil
}

