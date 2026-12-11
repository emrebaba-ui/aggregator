# Gator

Gator is a Go CLI for following RSS feeds and aggregating posts. It stores users, feed subscriptions, and posts in PostgreSQL.

## Requirements

- [PostgreSQL](https://www.postgresql.org/) installed and running
- [Go](https://go.dev/doc/install) installed

Make sure that Go's bin directory (usually `$GOPATH/bin` or `$HOME/go/bin`) is in your `PATH`.

## Install

Install the CLI from the module:

```bash
go install github.com/emrebaba-ui/aggregator@latest
```

This uses [`go install`](https://pkg.go.dev/cmd/go#hdr-Compile_and_install_packages_and_dependencies) to compile and place the executable on Go's bin path as `aggregator` (matching the module name).

If you want to install it locally under the `gator` command name instead, run from the repository root:

```bash
go build -o "$(go env GOPATH)/bin/gator" .
```

## Set up the database

Create a PostgreSQL database:

```bash
createdb gator
```

Install and run [Goose](https://github.com/pressly/goose) from the repository root to apply the schema:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir sql/schema postgres "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable" up
```

Replace `<user>` and `<password>` with your PostgreSQL credentials. Use `sslmode=require` instead if that is required by your database.

## Configure Gator

Create `~/.gatorconfig.json` with a PostgreSQL connection URL:

```json
{
  "db_url": "postgres://<user>:<password>@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Gator reads this file every time it runs. `current_user_name` is updated automatically by `register` and `login`.

## Run Gator

Try a few commands:

```bash
# Create and log in as a user
gator register alice

# List users or switch users
gator users
gator login alice

# Add a feed (this also follows it)
gator addfeed "Wired" "https://www.wired.com/feed/rss"

# Manage subscriptions
gator feeds
gator follow "https://www.wired.com/feed/rss"
gator following
gator unfollow "https://www.wired.com/feed/rss"

# Continuously fetch feeds on an interval (e.g. 10s, 1m) and save posts
gator agg 10s

# Browse recent posts from feeds you follow (default limit: 2)
gator browse
gator browse 10

# Clear all users and their related data
gator reset
```
