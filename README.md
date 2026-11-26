# Gator

Gator is a multi-user RSS feed aggregator for the command line. Add feeds, follow the ones you like, let Gator collect their posts in the background, and read them right in your terminal.

## Requirements

- [Go](https://go.dev/doc/install) 1.21 or newer
- [PostgreSQL](https://www.postgresql.org/download/) 15 or newer, running locally
- [Goose](https://github.com/pressly/goose) (to create the database tables)

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
```

## Installation

Install the `gator` CLI with:

```sh
go install github.com/cfigueroab91/gator@latest
```

Make sure `$(go env GOPATH)/bin` is in your `PATH`, then check it works:

```sh
gator
```

Once installed, `gator` is a compiled binary: you don't need the Go toolchain to run it.

## Database setup

1. Create a database:

   ```sh
   psql 'postgres://postgres:postgres@localhost:5432/postgres' -c 'CREATE DATABASE gator;'
   ```

2. Clone this repository to get the migration files, then run them:

   ```sh
   git clone https://github.com/cfigueroab91/gator.git
   cd gator/sql/schema
   goose postgres 'postgres://postgres:postgres@localhost:5432/gator' up
   ```

Adjust the user, password, host and port to match your Postgres installation.

## Configuration

Create a file called `.gatorconfig.json` in your home directory (`~/.gatorconfig.json`):

```json
{
  "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

- `db_url` is your Postgres connection string. Keep `?sslmode=disable` for a local database.
- `current_user_name` is added automatically when you run `register` or `login`. Don't write it by hand.

## Usage

```sh
gator register alice          # create a user and log in as them
gator login alice             # switch to an existing user
gator users                   # list all users (the current one is marked)

gator addfeed "Hacker News" "https://news.ycombinator.com/rss"   # add a feed and follow it
gator feeds                   # list all feeds in the database
gator follow <feed_url>       # follow a feed added by another user
gator following               # list the feeds you follow
gator unfollow <feed_url>     # stop following a feed

gator agg 1m                  # collect posts from all feeds, one feed every minute
gator browse 10               # show the 10 latest posts from the feeds you follow
```

### Commands

| Command | Description |
|---|---|
| `register <name>` | Create a new user and set it as the current user |
| `login <name>` | Set the current user |
| `users` | List all users |
| `addfeed <name> <url>` | Add a feed and follow it automatically |
| `feeds` | List all feeds with the user who added them |
| `follow <url>` | Follow an existing feed |
| `following` | List the feeds the current user follows |
| `unfollow <url>` | Unfollow a feed |
| `agg <duration>` | Long-running aggregator (`30s`, `1m`, `1h`...). Stop it with `Ctrl+C` |
| `browse [limit]` | Show the latest posts (default limit: 2) |
| `reset` | Delete all users and their data (development only) |

### Running the aggregator

`agg` is meant to stay running in one terminal while you use Gator in another. Please use a reasonable interval (for example `1m` or more) so you don't flood the servers you fetch from.

## Development

```sh
go run . <command> [args]
```

Queries live in `sql/queries` and are compiled to Go with [sqlc](https://sqlc.dev/):

```sh
sqlc generate
```
