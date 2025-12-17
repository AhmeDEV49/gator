# Gator

A CLI tool to aggregate and browse RSS feeds from your terminal.

## Prerequisites

- **Go** (1.19 or later)
- **PostgreSQL** (running locally or remotely)

## Installation

Install the CLI tool using Go:

```bash
go install
```

## Setup

### 1. Database Setup

Create a PostgreSQL database:

```bash
createdb gator
```

Run the migrations using goose:

```bash
cd sql/schema
goose postgres "postgres://postgres:@localhost:5432/gator?sslmode=disable" up
```

### 2. Configuration

Create a config file at `~/.gatorconfig.json`:

```json
{
  "db_url": "postgres://postgres:@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Replace the `db_url` with your PostgreSQL connection string.

## Usage

### Register a user

```bash
gator register <username>
```

### Add an RSS feed

```bash
gator addfeed "Feed Name" https://example.com/feed.xml
```

### Follow a feed

```bash
gator follow https://example.com/feed.xml
```

### Start aggregating feeds

```bash
gator agg 30s
```

This fetches new posts every 30 seconds.

### Browse posts

```bash
gator browse 10
```

Shows the 10 most recent posts from feeds you follow.

### Other Commands

- `gator login <username>` - Switch to a different user
- `gator users` - List all users
- `gator feeds` - List all feeds
- `gator following` - Show feeds you're following
- `gator unfollow <feed_url>` - Unfollow a feed

## Example Workflow

```bash
# Register a new user
gator register alice

# Add and follow a feed
gator addfeed "Hacker News" https://hnrss.org/newest
gator follow https://hnrss.org/newest

# Start aggregating in the background
gator agg 1m &

# Browse the latest posts
gator browse 5
```