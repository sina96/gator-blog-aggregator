package commands

import (
	"context"
	"fmt"

	"github.com/sina96/gator-blog-aggregator/internal/app"
	"github.com/sina96/gator-blog-aggregator/internal/database"
)

type Command struct {
	Name string
	Args []string
}

type Handler func(*app.State, Command) error

type Registry struct {
	handlers map[string]Handler
}

func New() *Registry {
	return &Registry{handlers: make(map[string]Handler)}
}

func (r *Registry) Run(state *app.State, cmd Command) error {
	if handler, ok := r.handlers[cmd.Name]; ok {
		return handler(state, cmd)
	}
	return fmt.Errorf("unknown command: %s", cmd.Name)
}

func (r *Registry) Register(name string, handler Handler) {
	r.handlers[name] = handler
}

func MiddlewareLoggedIn(handler func(*app.State, Command, database.User) error) Handler {
	return func(state *app.State, cmd Command) error {
		if state.Cfg.CurrentUserName == "" {
			return fmt.Errorf("You must be logged in to use this command")
		}

		user, err := state.DB.GetUser(context.Background(), state.Cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(state, cmd, user)
	}
}

func RegisterDefaults(registry *Registry) {
	registry.Register("login", handlerLogin)
	registry.Register("register", handlerRegister)
	registry.Register("reset", handlerReset)
	registry.Register("users", handlerGetAllUsers)
	registry.Register("agg", handlerAggregate)
	registry.Register("addfeed", MiddlewareLoggedIn(handlerAddFeed))
	registry.Register("feeds", handlerGetFeeds)
	registry.Register("follow", MiddlewareLoggedIn(handlerFeedFollow))
	registry.Register("unfollow", MiddlewareLoggedIn(handlerFeedUnfollow))
	registry.Register("following", MiddlewareLoggedIn(handlerGetFeedFollowsForUser))
	registry.Register("browse", MiddlewareLoggedIn(handlerBrowse))
}
