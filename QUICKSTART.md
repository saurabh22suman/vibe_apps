# Vibe Apps - Quick Start Guide

## Prerequisites
- Docker & Docker Compose
- Git (for cloning)

## 🚀 Quick Start (Recommended)

1. **Start the application:**
   ```bash
   # Windows
   setup.bat
   
   # Linux/Mac
   chmod +x setup.sh
   ./setup.sh
   ```

2. **Access the application:**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080/api/apps
   - Health check: http://localhost:8080/health

## 🛠 Manual Setup

If you prefer to run commands manually:

```bash
# 1. Create environment file
cp .env.example .env

# 2. Build and start services
docker-compose up --build -d

# 3. View logs (optional)
docker-compose logs -f

# 4. Stop services when done
docker-compose down
```

## 📋 What's Included

### Sample Data
The app comes pre-loaded with 5 example projects:
- TaskFlow Pro (productivity app, 75% complete)
- Expense Tracker (finance app, completed)
- Code Snippet Manager (developer tools, idea phase)
- Recipe Finder (AI-powered app, archived)
- Fitness Tracker (health app, 30% complete)

### Features
- ✅ Dashboard with project overview
- ✅ Add/Edit/Delete projects
- ✅ Progress tracking with visual progress bars
- ✅ Status filtering (idea, in_progress, completed, archived)
- ✅ Tagging system for organization
- ✅ GitHub repository linking
- ✅ Notes and descriptions
- ✅ Responsive design with TailwindCSS

## 🔧 Development

### Backend Development
```bash
cd backend
go mod tidy
go run main.go
```

### Frontend Development
```bash
cd frontend
npm install
npm run dev
```

### Database Access
```bash
# Connect to PostgreSQL
docker exec -it vibe_apps_db psql -U postgres -d vibe_apps

# View all apps
SELECT * FROM apps;
```

## 📁 Project Structure

```
vibe_apps/
├── docker-compose.yml     # Multi-service orchestration
├── backend/              # Go + Gin + SQLC
│   ├── main.go
│   ├── db/
│   └── internal/handlers/
├── frontend/             # SvelteKit + TailwindCSS
│   └── src/
│       ├── routes/
│       └── lib/
└── database/
    └── init.sql          # Schema + seed data
```

## 🐛 Troubleshooting

**Port conflicts:**
```bash
# Stop services and change ports in docker-compose.yml
docker-compose down
# Edit ports in docker-compose.yml, then:
docker-compose up -d
```

**Database issues:**
```bash
# Reset database
docker-compose down -v
docker-compose up -d
```

**View logs:**
```bash
docker-compose logs backend
docker-compose logs frontend
docker-compose logs db
```

Happy vibe-coding! 🎉
