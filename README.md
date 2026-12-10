# Gator

Gator is a Go CLI for following RSS feeds. It stores users and feed subscriptions in PostgreSQL.

## Requirements

- [PostgreSQL](https://www.postgresql.org/) installed and running
- [Go](https://go.dev/doc/install) installed

Make sure that Go's bin directory (usually `$GOPATH/bin` or `$HOME/go/bin`) is in your `PATH`.

## Install

Install the `gator` CLI from the module:

```bash
go install github.com/emrebaba-ui/aggregator@latest
```

This uses [`go install`](https://pkg.go.dev/cmd/go#hdr-Compile_and_install_packages_and_dependencies) to compile and place the executable on Go's bin path.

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
gator addfeed "Boot.dev" "https://blog.boot.dev/index.xml"

# Manage subscriptions
gator feeds
gator follow "https://example.com/feed.xml"
gator following
gator unfollow "https://example.com/feed.xml"

# Fetch a feed (defaults to the Wagslane feed if no URL is supplied)
gator agg "https://blog.boot.dev/index.xml"

# Clear all users and their related data
gator reset
```
