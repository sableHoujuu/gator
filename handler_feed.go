package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/sableHoujuu/blogAggregator/internal/database"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		log.Fatalf("usage: %s <time_between_reqs>", cmd.name)
	}

	time_between_reqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %v\n", time_between_reqs)

	ticker := time.NewTicker(time_between_reqs)
	for ; ; <-ticker.C {
		err := scrapeFeeds(s)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 2 {
		log.Fatalf("usage: %s <name> <url>", cmd.name)
	}

	name, url := cmd.args[0], cmd.args[1]

	feedParams := database.AddFeedParams{
		ID:        uuid.New(),
		Name:      name,
		Url:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
	}
	feed, err := s.db.AddFeed(context.Background(), feedParams)
	if err != nil {
		return err
	}
	fmt.Print(feed)

	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	_, err = s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	if len(cmd.args) != 0 {
		log.Fatalf("usage: %s", cmd.name)
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return err
	}

	for i := range len(feeds) {
		user, err := s.db.GetUserFromId(context.Background(), feeds[i].UserID)
		if err != nil {
			return err
		}

		fmt.Printf("Name: %s | URL: %s | AddedBy: %s\n", feeds[i].Name, feeds[i].Url, user.Name)
	}
	return nil
}

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		log.Fatalf("usage: %s <url>", cmd.name)
	}

	feed, err := s.db.GetFeedFromUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		UserID:    user.ID,
		FeedID:    feed.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	followInfo, err := s.db.CreateFeedFollow(context.Background(), params)
	if err != nil {
		return err
	}

	fmt.Println(followInfo)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 0 {
		log.Fatalf("usage: %s", cmd.name)
	}

	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	for i := range len(feeds) {
		fmt.Printf("%s\n", feeds[i].FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		log.Fatalf("usage: %s <feed_url>", cmd.name)
	}

	feed, err := s.db.GetFeedFromUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}

	params := database.UnfollowFeedParams{
		FeedID: feed.ID,
		UserID: user.ID,
	}

	err = s.db.UnfollowFeed(context.Background(), params)
	if err != nil {
		return err
	}

	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int32
	if len(cmd.args) != 1 {
		limit = 2
	} else {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			log.Fatal("argument must be a number")
		}
		limit = int32(n)
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}
	posts, err := s.db.GetPostsForUser(context.Background(), params)
	if err != nil {
		log.Fatal(err)
	}

	for i := range len(posts) {
		fmt.Printf("Title: %s\nDescription: %s\n", posts[i].Title.String, posts[i].Description)
	}

	return nil
}
