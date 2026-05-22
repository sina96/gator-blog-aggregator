package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sina96/gator-blog-aggregator/internal/app"
	"github.com/sina96/gator-blog-aggregator/internal/database"
)

func handlerLogin(state *app.State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("username is required")
	}

	user, err := state.DB.GetUser(context.Background(), cmd.Args[0])
	if err != nil {
		return fmt.Errorf("User not found in database")
	}

	if err := state.Cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("logged in as %s\n", user.Name)
	return nil
}

func handlerRegister(state *app.State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("name is required")
	}

	if _, err := state.DB.GetUser(context.Background(), cmd.Args[0]); err == nil {
		return fmt.Errorf("User already exists")
	}

	user, err := state.DB.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      cmd.Args[0],
	})
	if err != nil {
		return err
	}

	if err := state.Cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("User %s registered successfully. You are now logged in as %v\n", user.Name, user)
	return nil
}

func handlerReset(state *app.State, _ Command) error {
	if err := state.DB.DeleteAllUsers(context.Background()); err != nil {
		return err
	}
	fmt.Println("All users deleted successfully")
	return nil
}

func handlerGetAllUsers(state *app.State, _ Command) error {
	users, err := state.DB.GetAllUsers(context.Background())
	if err != nil {
		return err
	}

	for _, user := range users {
		if user.Name == state.Cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}

	return nil
}
