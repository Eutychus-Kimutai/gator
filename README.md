# Gator CLI

Gator is a Go CLI app for following RSS feeds and browsing posts stored in PostgreSQL.

## Prerequisites

You need both of these installed before running Gator:

- **Go** (the project targets Go `1.25.x` in `go.mod`)
- **PostgreSQL** (local or remote instance)

## Install the CLI

From this repository root:

```bash
go install .
```

Or install directly from the module path:

```bash
go install github.com/Eutychus-Kimutai/gator@latest
```

Make sure your Go bin directory is in your PATH (commonly `$HOME/go/bin`) so the `main` binary is runnable from anywhere.

## Database setup

1. Create a PostgreSQL database (example name: `gator`).
2. Apply the schema SQL files in order:
   - `sql/schema/001_users.sql`
   - `sql/schema/002_feeds.sql`
   - `sql/schema/003_feed_follows.sql`
   - `sql/schema/004_posts.sql`

Example:

```bash
createdb gator
psql "postgres://localhost:5432/gator?sslmode=disable" -f sql/schema/001_users.sql
psql "postgres://localhost:5432/gator?sslmode=disable" -f sql/schema/002_feeds.sql
psql "postgres://localhost:5432/gator?sslmode=disable" -f sql/schema/003_feed_follows.sql
psql "postgres://localhost:5432/gator?sslmode=disable" -f sql/schema/004_posts.sql
```

## Config file setup

Create `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://localhost:5432/gator?sslmode=disable",
  "Current_user_name": ""
}
```

- `db_url`: your PostgreSQL connection string
- `Current_user_name`: active CLI user (the app sets this when you register/login)

## Run the program

You can run with Go directly:

```bash
go run . <command> [args]
```

Or run the installed binary:

```bash
gator <command> [args]
```

## Useful commands

- Register and set current user:

```bash
gator register alice
```

- Login as an existing user:

```bash
gator login alice
```

- List users:

```bash
gator users
```

- Add a feed (requires login):

```bash
gator addfeed "Boot.dev" "https://blog.boot.dev/index.xml"
```

- Follow/unfollow a feed URL:

```bash
gator follow "https://blog.boot.dev/index.xml"
gator unfollow "https://blog.boot.dev/index.xml"
```

- Start feed aggregation (example: every 30 seconds):
  - To stop `agg`:
    - **macOS:** press `Control + C`
    - **Linux:** press `Ctrl + C`
    - **Windows:** press `Ctrl + C`

```bash
gator agg 30s
```

- Browse recent posts: (example: return 3 posts)

```bash
gator browse 3
```

- Show all feeds:

```bash
gator feeds
```

- Show feeds you follow:

```bash
gator following
```

- Reset users table:

```bash
gator reset
```
