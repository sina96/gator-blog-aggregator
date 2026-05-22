# Gator

Gator is a Boot.dev assignment project: a CLI RSS aggregator written in Go with PostgreSQL for persistence.

The codebase is organized so that the root `main.go` is a thin entrypoint, with most of the application logic split into internal packages for app bootstrap, commands, RSS parsing, config, and database access.

## Requirements

To run the program, you need:

- Go installed
- PostgreSQL installed and running

## Install

You can install the CLI with `go install`:

```sh
go install github.com/sina96/gator-blog-aggregator@latest
```

If you are working from a local checkout, you can also run it directly with:

```sh
go run .
```

## Project Layout

- `main.go`: thin CLI entrypoint
- `internal/app`: application bootstrap and shared state
- `internal/commands`: command registry, middleware, and handlers
- `internal/rss`: RSS fetching and date parsing
- `internal/config`: config file loading and updates
- `internal/database`: generated sqlc query code

## Configuration

Gator reads its config from `~/.gatorconfig.json`.

Example:

```json
{
  "db_url": "postgres://localhost:5432/gator?sslmode=disable"
}
```

You also need a PostgreSQL database created for the app, for example `gator`, and the project migrations applied before using the CLI.

## Running the Program

If you installed with `go install`, run commands like:

```sh
gator register your-name
gator login your-name
```

If you are running from the repo:

```sh
go run . register your-name
go run . login your-name
```

## Example Commands

Some useful commands:

- `register <name>`: create a user and log in as that user
- `login <name>`: log in as an existing user
- `users`: list users
- `addfeed <name> <url>`: add a feed and automatically follow it
- `feeds`: list feeds in the database
- `follow <url>`: follow an existing feed
- `unfollow <url>`: unfollow a feed
- `following`: list the feeds followed by the current user
- `agg <duration>`: continuously scrape feeds, for example `agg 1m`
- `browse [limit]`: browse recent posts for the current user, default limit is `2`
- `reset`: delete all users

## Extending the Project

- Add sorting and filtering options to the `browse` command
- Add pagination to the `browse` command
- Add concurrency to the `agg` command so that it can fetch more frequently
- Add a search command that allows for fuzzy searching of posts
- Add bookmarking or liking posts
- Add a TUI that allows you to select a post in the terminal and view it in a more readable format, either in the terminal or in a browser
- Add an HTTP API, plus authentication and authorization, so other users can interact with the service remotely
- Write a service manager that keeps the `agg` command running in the background and restarts it if it crashes
