package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cfigueroab91/gator/internal/database"
	"github.com/google/uuid"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("el comando login requiere un nombre de usuario")
	}
	name := cmd.args[0]

	// Verifica que el usuario exista antes de cambiar la config
	_, err := s.db.GetUser(context.Background(), name)
	if err != nil {
		return fmt.Errorf("el usuario %q no existe: %w", name, err)
	}

	if err := s.cfg.SetUser(name); err != nil {
		return err
	}

	fmt.Printf("El usuario ha sido establecido a: %s\n", name)
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("el comando register requiere un nombre de usuario")
	}
	name := cmd.args[0]

	now := time.Now()
	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
	})
	if err != nil {
		return fmt.Errorf("no se pudo crear el usuario: %w", err)
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Println("Usuario creado con éxito")
	fmt.Printf("%+v\n", user)
	return nil
}

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		return fmt.Errorf("no se pudo resetear la base de datos: %w", err)
	}

	fmt.Println("Base de datos reseteada con éxito")
	return nil
}

func handlerListUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("no se pudieron obtener los usuarios: %w", err)
	}

	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("uso: agg <time_between_reqs> (ejemplo: 1m)")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("duración inválida %q: %w", cmd.args[0], err)
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeFeeds(s)
	}
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("uso: addfeed <nombre> <url>")
	}
	name := cmd.args[0]
	url := cmd.args[1]

	now := time.Now()
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("no se pudo crear el feed: %w", err)
	}

	// El usuario que crea el feed lo sigue automáticamente
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("no se pudo seguir el feed creado: %w", err)
	}

	fmt.Println("Feed creado con éxito")
	fmt.Printf("%+v\n", feed)
	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("no se pudieron obtener los feeds: %w", err)
	}

	if len(feeds) == 0 {
		fmt.Println("No hay feeds registrados")
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("* Nombre: %s\n", feed.FeedName)
		fmt.Printf("  URL: %s\n", feed.FeedUrl)
		fmt.Printf("  Creado por: %s\n", feed.UserName)
	}
	return nil
}
