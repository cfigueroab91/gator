package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/cfigueroab91/gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("uso: follow <url>")
	}
	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("no se encontró el feed: %w", err)
	}

	now := time.Now()
	follow, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("no se pudo seguir el feed: %w", err)
	}

	fmt.Printf("%s ahora sigue el feed %s\n", follow.UserName, follow.FeedName)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("no se pudieron obtener los feeds seguidos: %w", err)
	}

	for _, f := range follows {
		fmt.Printf("* %s\n", f.FeedName)
	}
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("uso: unfollow <url>")
	}
	url := cmd.args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		return fmt.Errorf("no se encontró el feed: %w", err)
	}

	err = s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("no se pudo dejar de seguir el feed: %w", err)
	}

	fmt.Printf("%s dejó de seguir %s\n", user.Name, feed.Name)
	return nil
}

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) > 0 {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil || n < 1 {
			return fmt.Errorf("el límite debe ser un número positivo: %q", cmd.args[0])
		}
		limit = n
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("no se pudieron obtener los posts: %w", err)
	}

	for _, p := range posts {
		fmt.Printf("%s | %s\n", p.FeedName, p.Title)
		if p.PublishedAt.Valid {
			fmt.Printf("  Publicado: %s\n", p.PublishedAt.Time.Format(time.RFC1123))
		}
		fmt.Printf("  %s\n", p.Url)
		if p.Description.Valid {
			fmt.Printf("  %s\n", p.Description.String)
		}
		fmt.Println()
	}
	return nil
}
