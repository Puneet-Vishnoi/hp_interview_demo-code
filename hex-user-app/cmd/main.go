package main

import (
	handler "hex-user-app/internal/adapter/http"
	postgres "hex-user-app/internal/adapter/postgres"

	service "hex-user-app/internal/application"
	"log"
	"net/http"
	
	"hex-user-app/package/config"
	"hex-user-app/package/db"

	_ "github.com/lib/pq"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	dbConn, err := db.NewPostgresConnection(cfg.DBURL)
	if err != nil {
		log.Println("DB connect error:", err)
		log.Fatal(err)
	}

	repo := postgres.NewPostgresRepo(dbConn)
	userService := service.NewUserService(repo)
	handler := handler.NewUserHandler(userService)

	http.HandleFunc("/register", handler.RegisterUser)
	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
