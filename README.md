# 🦁 Literary Lions Forum

A digital forum for the Literary Lions book club — built with Go, SQLite, and Docker.

## Features

### Core
- **User Authentication** — Register with unique email/username, login with email/password, session management via UUID cookies with expiration
- **Posts & Comments** — Create, view, and delete posts; comment on discussions; visible to all users (registered or not)
- **Categories** — Associate posts with categories (Fiction, Sci-Fi, Mystery, Poetry, etc.); filter by category
- **Like/Dislike** — Toggle reactions on posts and comments; counts visible to everyone
- **Filtering** — Filter by category, your own posts, or posts you've liked
- **Search** — Full-text search across post titles and content

### Bonus
- **Image Uploads** — Attach images (JPG, PNG, GIF, WebP) to posts
- **User Profiles** — Profile pages with bio, avatar, post count, comment count, and likes received
- **Password Encryption** — bcrypt hashing
- **Rate Limiting** — Per-IP request throttling
- **Responsive Design** — Mobile-friendly layout

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.21 |
| Database | SQLite3 (via go-sqlite3) |
| Sessions | UUID v4 (gofrs/uuid) |
| Passwords | bcrypt (golang.org/x/crypto) |
| Frontend | HTML templates, vanilla CSS & JS |
| Container | Docker multi-stage build |

## Project Structure

```
literary-lions-forum/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── database/
│   │   ├── database.go       # DB init, schema, seed data
│   │   ├── users.go          # User queries
│   │   ├── sessions.go       # Session queries
│   │   ├── posts.go          # Post & category queries
│   │   ├── comments.go       # Comment queries
│   │   └── reactions.go      # Reaction queries
│   ├── handlers/
│   │   ├── auth.go           # Register, login, logout
│   │   ├── posts.go          # Post CRUD, home page
│   │   ├── comments.go       # Comment creation
│   │   ├── reactions.go      # Like/dislike API
│   │   └── profile.go        # User profiles
│   ├── middleware/
│   │   ├── auth.go           # Authentication middleware
│   │   └── ratelimit.go      # Rate limiting
│   ├── models/
│   │   └── models.go         # Data structures
│   └── utils/
│       └── utils.go          # Password hashing, UUID, helpers
├── templates/                 # HTML templates
│   ├── base.html
│   ├── home.html
│   ├── login.html
│   ├── register.html
│   ├── post.html
│   ├── create_post.html
│   ├── profile.html
│   ├── edit_profile.html
│   └── error.html
├── static/
│   ├── css/style.css
│   ├── js/main.js
│   └── uploads/
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── go.mod
└── README.md
```

## Database Schema (ERD)

```
┌──────────┐     ┌───────────┐     ┌────────────┐
│  users   │     │   posts   │     │ categories │
├──────────┤     ├───────────┤     ├────────────┤
│ id (PK)  │◄──┐ │ id (PK)   │  ┌─►│ id (PK)    │
│ email    │   │ │ user_id(FK)│──┘  │ name       │
│ username │   │ │ title     │     │ description│
│ password │   │ │ content   │     │ emoji      │
│ avatar   │   │ │ image_url │     └────────────┘
│ bio      │   │ │ created_at│          ▲
│ created  │   │ │ updated_at│          │
└──────────┘   │ └───────────┘          │
               │       │          ┌─────────────────┐
               │       │          │ post_categories  │
               │       ▼          ├─────────────────┤
               │ ┌───────────┐   │ post_id (FK,PK) │
               │ │ comments  │   │ category_id(FK,PK)│
               │ ├───────────┤   └─────────────────┘
               ├─│ id (PK)   │
               │ │ post_id(FK)│
               │ │ user_id(FK)│──┐
               │ │ content   │  │
               │ │ created_at│  │
               │ └───────────┘  │
               │                │
               │ ┌───────────┐  │
               │ │ reactions  │  │
               │ ├───────────┤  │
               └─│ id (PK)   │  │
                 │ user_id(FK)│──┘
                 │ target_type│
                 │ target_id  │
                 │ value      │
                 └───────────┘

┌──────────┐
│ sessions │
├──────────┤
│ id (PK)  │  ← UUID
│ user_id  │
│ expires  │
└──────────┘
```

## Running with Docker

### Build and run

```bash
# Build the Docker image
docker build -t literary-lions-forum .

# Run the container
docker run -d \
  --name literary-lions \
  -p 8080:8080 \
  -v forum-data:/app/data \
  -v forum-uploads:/app/static/uploads \
  literary-lions-forum
```

### Using Docker Compose (recommended)

```bash
# Build and start
docker-compose up --build -d

# View logs
docker-compose logs -f

# Stop
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

### Docker maintenance

```bash
# List images with labels
docker images --filter "label=app.name=literary-lions-forum"

# List containers
docker ps --filter "name=literary-lions"

# Clean up unused objects
docker system prune -f
docker volume prune -f
```

Visit **http://localhost:8080** after starting.

## Running without Docker

Requires Go 1.21+ and GCC (for CGO/sqlite3):

```bash
# Install dependencies
go mod tidy

# Run
go run ./cmd/main.go

# Or build and run
go build -o forum ./cmd/main.go
./forum
```

Environment variables:
- `PORT` — Server port (default: `8080`)
- `DB_PATH` — SQLite database path (default: `./forum.db`)

## SQL Queries Used

The application uses all required query types:

- **CREATE** — Table creation in `database.go` (users, posts, comments, reactions, sessions, categories, post_categories)
- **INSERT** — User registration, post/comment creation, reactions, sessions, category seeding
- **SELECT** — Post listing with joins/subqueries, filtering, user lookup, session validation, reaction counts

## License

Educational project for the Literary Lions book club.
