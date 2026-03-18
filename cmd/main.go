package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"literary-lions-forum/internal/database"
	"literary-lions-forum/internal/handlers"
	"literary-lions-forum/internal/middleware"
	"literary-lions-forum/internal/utils"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./forum.db"
	}

	// Initialize database
	if err := database.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Clean up expired sessions periodically
	go func() {
		for {
			database.DeleteExpiredSessions()
			time.Sleep(1 * time.Hour)
		}
	}()

	// Parse templates — each page is paired with base.html
	renderer, err := utils.NewTemplateRenderer("templates")
	if err != nil {
		log.Fatalf("Failed to parse templates: %v", err)
	}

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(renderer)
	postHandler := handlers.NewPostHandler(renderer)
	profileHandler := handlers.NewProfileHandler(renderer)

	// Rate limiter: 100 requests per minute per IP
	rateLimiter := middleware.NewRateLimiter(100, time.Minute)

	// Set up routes
	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Auth routes
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			authHandler.RegisterPage(w, r)
		} else if r.Method == http.MethodPost {
			authHandler.Register(w, r)
		}
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			authHandler.LoginPage(w, r)
		} else if r.Method == http.MethodPost {
			authHandler.Login(w, r)
		}
	})
	mux.HandleFunc("/logout", authHandler.Logout)

	// Post routes
	mux.HandleFunc("/", postHandler.HomePage)
	mux.HandleFunc("/post/new", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			middleware.RequireAuth(postHandler.CreatePostPage)(w, r)
		} else if r.Method == http.MethodPost {
			middleware.RequireAuth(postHandler.CreatePost)(w, r)
		}
	})
	mux.HandleFunc("/post/delete", middleware.RequireAuth(postHandler.DeletePost))
	mux.HandleFunc("/post/", postHandler.ViewPost)

	// Comment routes
	mux.HandleFunc("/comment", middleware.RequireAuth(handlers.CreateComment))

	// Reaction routes
	mux.HandleFunc("/react", handlers.HandleReaction)

	// Profile routes
	mux.HandleFunc("/profile/edit", middleware.RequireAuth(profileHandler.EditProfile))
	mux.HandleFunc("/profile/", profileHandler.ViewProfile)

	// Apply middleware chain
	handler := rateLimiter.Limit(middleware.AuthMiddleware(mux))

	fmt.Printf("\n🦁 Literary Lions Forum is running!\n")
	fmt.Printf("   http://localhost:%s\n\n", port)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
