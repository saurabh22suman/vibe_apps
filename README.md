# Vibe Apps Tracker

A lightweight single-page application (SPA) to track your personal "vibe-coded" projects.

## Tech Stack

- **Frontend**: SvelteKit + TailwindCSS
- **Backend**: Go (Golang) with Gin framework + SQLC for PostgreSQL queries
- **Database**: PostgreSQL (running in Docker)
- **Containerization**: Docker Compose

## Features

### Core Functionality (MVP)

- **App Management (CRUD)**: Create, read, update, and delete project entries
- **Project Tracking**: Monitor completion status and progress percentage
- **Tagging System**: Organize projects with custom tags
- **Repository Links**: Connect projects to GitHub repositories
- **Notes**: Add detailed notes and documentation for each project

### UI Pages

- **Dashboard**: List all apps with progress bars and status filters
- **Add/Edit App Form**: Create and modify project entries
- **App Details Page**: View comprehensive project information

### Backend API

- `GET /api/apps` → List all apps (with optional status filter)
- `GET /api/apps/:id` → Get single app details
- `POST /api/apps` → Create new app
- `PUT /api/apps/:id` → Update existing app
- `DELETE /api/apps/:id` → Delete app

## Project Structure

```
vibe_apps/
├── docker-compose.yml          # Docker orchestration
├── database/
│   └── init.sql               # Database schema and seed data
├── backend/                   # Go backend service
│   ├── main.go               # Application entry point
│   ├── go.mod                # Go module dependencies
│   ├── sqlc.yaml            # SQLC configuration
│   ├── Dockerfile           # Backend container config
│   ├── db/
│   │   └── queries/
│   │       └── apps.sql     # SQL queries for SQLC
│   └── internal/
│       └── handlers/
│           └── app_handler.go # HTTP request handlers
└── frontend/                  # SvelteKit frontend
    ├── package.json          # Node.js dependencies
    ├── svelte.config.js      # SvelteKit configuration
    ├── tailwind.config.js    # TailwindCSS configuration
    ├── Dockerfile           # Frontend container config
    └── src/
        ├── app.html         # HTML template
        ├── app.css          # Global styles
        ├── lib/
        │   ├── api.ts       # API client utilities
        │   └── AppCard.svelte # Project card component
        └── routes/          # SvelteKit routes
            ├── +layout.svelte      # Main layout
            ├── +page.svelte        # Dashboard
            ├── +page.server.ts     # Server-side data loading
            └── apps/
                ├── new/
                │   └── +page.svelte     # New app form
                └── [id]/
                    ├── +page.svelte         # App details
                    ├── +page.server.ts      # App data loading
                    └── edit/
                        ├── +page.svelte     # Edit app form
                        └── +page.server.ts  # Edit data loading
```

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Node.js 18+ (for local frontend development)
- Go 1.21+ (for local backend development)

### Quick Start with Docker

1. **Clone and navigate to the project:**
   ```bash
   cd vibe_apps
   ```

2. **Start all services:**
   ```bash
   docker-compose up --build
   ```

3. **Access the application:**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - Database: localhost:5432

### Local Development

#### Backend Setup

1. **Navigate to backend directory:**
   ```bash
   cd backend
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Generate SQLC code:**
   ```bash
   # Install SQLC if not already installed
   go install github.com/kyleconroy/sqlc/cmd/sqlc@latest
   
   # Generate database code
   sqlc generate
   ```

4. **Start PostgreSQL with Docker:**
   ```bash
   docker run --name vibe_apps_db -e POSTGRES_DB=vibe_apps -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=password -p 5432:5432 -d postgres:15-alpine
   ```

5. **Run database migrations:**
   ```bash
   # Connect to database and run the SQL from database/init.sql
   psql -h localhost -U postgres -d vibe_apps -f ../database/init.sql
   ```

6. **Start the backend server:**
   ```bash
   go run main.go
   ```

#### Frontend Setup

1. **Navigate to frontend directory:**
   ```bash
   cd frontend
   ```

2. **Install dependencies:**
   ```bash
   npm install
   ```

3. **Start development server:**
   ```bash
   npm run dev
   ```

## Database Schema

The application uses a single `apps` table with the following structure:

```sql
CREATE TABLE apps (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  idea TEXT,
  repo TEXT,
  status TEXT CHECK (status IN ('idea', 'in_progress', 'completed', 'archived')) DEFAULT 'idea',
  completion_percent INT CHECK (completion_percent BETWEEN 0 AND 100) DEFAULT 0,
  tags TEXT[],
  notes TEXT,
  created_at TIMESTAMP DEFAULT NOW(),
  updated_at TIMESTAMP DEFAULT NOW()
);
```

### Sample Data

The database is initialized with example projects to demonstrate the application's features:

- TaskFlow Pro (productivity app, 75% complete)
- Expense Tracker (finance app, completed)
- Code Snippet Manager (developer tools, idea phase)
- Recipe Finder (AI-powered app, archived)
- Fitness Tracker (health app, 30% complete)

## API Documentation

### Get Apps
```
GET /api/apps?status=<optional_status>
```
Returns a list of all apps, optionally filtered by status.

### Get Single App
```
GET /api/apps/:id
```
Returns details for a specific app.

### Create App
```
POST /api/apps
Content-Type: application/json

{
  "name": "My App",
  "idea": "A great app idea",
  "repo": "https://github.com/user/repo",
  "status": "idea",
  "completion_percent": 0,
  "tags": ["web", "mobile"],
  "notes": "Initial notes"
}
```

### Update App
```
PUT /api/apps/:id
Content-Type: application/json

{
  "name": "Updated App Name",
  "idea": "Updated description",
  "repo": "https://github.com/user/updated-repo",
  "status": "in_progress",
  "completion_percent": 50,
  "tags": ["web", "mobile", "api"],
  "notes": "Updated notes"
}
```

### Delete App
```
DELETE /api/apps/:id
```
Deletes the specified app.

## Development Notes

### Backend
- Uses SQLC for type-safe SQL queries
- Gin framework for HTTP routing and middleware
- PostgreSQL with array support for tags
- CORS enabled for frontend integration

### Frontend
- SvelteKit for modern web development
- TailwindCSS for utility-first styling
- TypeScript for type safety
- Server-side rendering for better SEO and performance

### Database
- PostgreSQL with proper indexing for performance
- Check constraints for data validation
- Automatic timestamps for audit trails

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

MIT License - feel free to use this project as a foundation for your own vibe-coded tracking system!
