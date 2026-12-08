package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"zadanie2/internal/database"
	"zadanie2/internal/handlers"
	"zadanie2/internal/repository"
)

func main() {
	// Загружаем настройки из .env
	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, используем системные переменные")
	}

	// Получаем порт сервера
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Получаем путь к базе данных
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "expenses.db"
	}

	// Получаем секрет для подписи сессий
	sessionSecret := os.Getenv("SESSION_SECRET")
	if sessionSecret == "" {
		log.Fatal("Переменная SESSION_SECRET не задана в .env")
	}

	handlers.SetSessionSecret(sessionSecret)

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db, "migrations"); err != nil {
		log.Fatal(err)
	}

	repo := repository.NewExpenseRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	userRepo := repository.NewUserRepository(db)

	auth, err := handlers.NewAuthHandler(userRepo, "web/templates")
	if err != nil {
		log.Fatal(err)
	}

	expenses, err := handlers.NewExpenseHandler(repo, categoryRepo, "web/templates")
	if err != nil {
		log.Fatal(err)
	}
	stats := handlers.NewStatsHandler(repo)

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.NotFound)

	// Этап 1
	mux.HandleFunc("GET /{$}", handlers.Home)
	mux.HandleFunc("GET /about", handlers.About)
	mux.HandleFunc("/ping", handlers.Ping)

	// Статика
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Траты (CRUD)
	mux.HandleFunc("GET /expenses/export", expenses.Export)
	mux.HandleFunc("GET /expenses", expenses.List)
	mux.HandleFunc("GET /expenses/new", expenses.NewForm)
	mux.HandleFunc("POST /expenses", expenses.Create)
	mux.HandleFunc("GET /expenses/{id}/edit", expenses.EditForm)
	mux.HandleFunc("POST /expenses/{id}/edit", expenses.Update)
	mux.HandleFunc("POST /expenses/{id}/delete", expenses.Delete)

	mux.HandleFunc("/register", auth.Register)
	mux.HandleFunc("/login", auth.Login)
	mux.HandleFunc("/logout", auth.Logout)

	mux.HandleFunc("GET /api/stats/by-category", stats.ByCategory)
	mux.HandleFunc("GET /api/stats/by-month", stats.ByMonth)
	mux.HandleFunc("GET /stats", stats.Page)

	log.Printf("Сервер запущен: http://localhost:%s/expenses", port)

	handler := handlers.LoggingMiddleware(
		handlers.RecoveryMiddleware(mux),
	)

	log.Fatal(http.ListenAndServe(":"+port, handler))
}
