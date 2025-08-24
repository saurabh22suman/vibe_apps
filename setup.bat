@echo off
echo Setting up Vibe Apps development environment...

REM Check if Docker is running
docker version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker is not running or not installed. Please start Docker and try again.
    exit /b 1
)

REM Create .env file from example if it doesn't exist
if not exist .env (
    copy .env.example .env
    echo Created .env file from .env.example
)

REM Build and start services
echo Building and starting services...
docker-compose up --build -d

REM Wait for database to be ready
echo Waiting for database to be ready...
timeout /t 10 /nobreak >nul

echo Setup complete!
echo.
echo Services running:
echo - Frontend: http://localhost:3000
echo - Backend API: http://localhost:8080
echo - Database: localhost:5432
echo.
echo To view logs: docker-compose logs -f
echo To stop services: docker-compose down

pause
