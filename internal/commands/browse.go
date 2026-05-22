package commands

import (
	"context"
	"fmt"
	"strconv"

	"github.com/sina96/gator-blog-aggregator/internal/app"
	"github.com/sina96/gator-blog-aggregator/internal/database"
)

func handlerBrowse(state *app.State, cmd Command, user database.User) error {
	limit := int32(2)
	if len(cmd.Args) > 1 {
		return fmt.Errorf("too many arguments: %d", len(cmd.Args))
	}

	if len(cmd.Args) == 1 {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
		}
		limit = int32(parsedLimit)
	}

	posts, err := state.DB.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	})
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println(post.Title.String)
	}

	return nil
}
