package main

import (
	"context"
	"time"
	"errors"
	"fmt"
	"log"
	"strconv"
	"os"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/arey-dev/gator/internal/database"
)

func handlerFollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 1 {
		return errors.New("expectes one argument")
	}

	url := cmd.Args[0]
	ctx :=  context.Background()

	feed, err := s.db.GetFeed(ctx, url)

	if err != nil {
		log.Fatal(err)
	}

	feedFollowParams := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	feedFollows, err := s.db.CreateFeedFollow(ctx, feedFollowParams)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("New Follow Created")
	fmt.Printf("User: %s\n", user.Name)
	fmt.Printf("Feed: %s\n", feedFollows.Name)

	return nil
}

func handlerUnfollow(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 1 {
		return errors.New("expectes one argument")
	}

	url := cmd.Args[0]
	ctx :=  context.Background()

	feed, err := s.db.GetFeed(ctx, url)

	if err != nil {
		log.Fatal(err)
	}

	unfollowFeedParams := database.DeleteFeedFollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	}

	err = s.db.DeleteFeedFollow(ctx, unfollowFeedParams)
	
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Unfollowed %s", feed.Name)

	return nil
}

func handlerFollowing(s *State, cmd Command, user database.User) error {
	ctx := context.Background()

	feedFollows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Following: ")
	for _, feedFollow := range feedFollows {
		fmt.Printf("%s\n", feedFollow.FeedName)
	}

	return nil
}

func handlerUsers(s *State, cmd Command) error {
	ctx := context.Background()
	
	users, err :=  s.db.GetUsers(ctx)

	if err != nil {
		fmt.Printf("%v\n", err)
		return err 
	}

	for _, user := range users {
		if user.Name == s.config.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}

func handlerFeeds(s *State, cmd Command) error {
	ctx := context.Background()

	feeds, err := s.db.GetFeedsWithUser(ctx)

	if err != nil {
		log.Fatal(err)
	}

	for _, feed := range feeds {
		fmt.Printf("Feed: %s\n", feed.Name)
		fmt.Printf("Url: %s\n", feed.Url)
		fmt.Printf("User: %s\n", feed.User)
	}

	return nil
}

func handlerBrowse(s *State, cmd Command, user database.User) error {
	var limit int32

	if len(cmd.Args) < 1 {
		limit = 2
	} else {
		cmdArg, err := strconv.ParseInt(cmd.Args[0], 10, 32)
		if err != nil {
			log.Fatal(err)
		}

		limit = int32(cmdArg)
	}

	ctx := context.Background()

	getUserPostsParams := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit: limit,
	}

	userPosts, err := s.db.GetPostsForUser(ctx, getUserPostsParams)

	if err != nil {
		log.Fatal(err)
	}

	for _, post := range userPosts {
		fmt.Printf("post: %s\n", post.Title)
	}

	return nil

}

func handlerAddFeed(s *State, cmd Command, user database.User) error {
	if len(cmd.Args) < 2 {
		return errors.New("expectes two arguments")
	}

	nameArg := cmd.Args[0]
	urlArg := cmd.Args[1]

	ctx := context.Background()

	params := database.CreateFeedParams{
		Name: nameArg,
		Url: urlArg,
		UserID: user.ID,
	}

	feed, err := s.db.CreateFeed(ctx, params)

	if err != nil {
		log.Fatal(err)
	}

	feedFollowParams := database.CreateFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}

	_, err = s.db.CreateFeedFollow(ctx, feedFollowParams)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(feed)
	
	return nil
}

func handlerAgg(s *State, cmd Command) error {
	if len(cmd.Args) < 1 {
		return errors.New("expectes one argument")
	}

	timeBetweenReqs, err := time.ParseDuration(cmd.Args[0])

	if err != nil {
		fmt.Printf("%v\n", err)
		return err 
	}

	ticker := time.NewTicker(timeBetweenReqs)

	fmt.Printf("Collecting feeds every %s\n", cmd.Args[0])

	for ; ; <-ticker.C {
		err = aggregate(s)

		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}

	return nil
}

func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) < 1 {
		return errors.New("username is required")
	}

	ctx := context.Background()

	user, err := s.db.GetUser(ctx, cmd.Args[0])

	if err != nil {
		os.Exit(1)
	}
	s.config.SetUser(user.Name)

	fmt.Printf("Username: %s has been set.\n", s.config.CurrentUserName)

	return nil
}

func handlerReset(s *State, cmd Command) error {
	ctx := context.Background()

	err := s.db.DeleteUsers(ctx)

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("Reset Successful")

	return nil
}

func handlerRegister(s *State, cmd Command) error {
	if len(cmd.Args) < 1 {
		return errors.New("name is required")
	}

	ctx := context.Background()
	
	userData := database.CreateUserParams{
		ID: uuid.New(),
		Name: cmd.Args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	newUser, err := s.db.CreateUser(ctx, userData)

	if err != nil {
		if isUniqueViolation(err) {
			os.Exit(1)
		}
		return err
	}

	s.config.SetUser(newUser.Name)
	fmt.Printf("New user is created: %s\n", newUser.Name)

	return nil
}

func isUniqueViolation(err error) bool {
    var pqErr *pq.Error
    return errors.As(err, &pqErr) && pqErr.Code == "23505" // unique_violation
}
