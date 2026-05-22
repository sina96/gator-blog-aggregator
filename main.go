package main

import (
	"fmt"
	"os"

	"github.com/sina96/gator-blog-aggregator/internal/app"
	"github.com/sina96/gator-blog-aggregator/internal/commands"
)

func main() {
	state, db, err := app.Bootstrap()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer db.Close()

	cmds := commands.New()
	commands.RegisterDefaults(cmds)

	if len(os.Args) < 2 {
		fmt.Println("Not enough arguments")
		os.Exit(1)
	}

	cmd := commands.Command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}

	if err := cmds.Run(state, cmd); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
