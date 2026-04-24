package main

import (
	"auth-jwt/config"
	"auth-jwt/database"
	"auth-jwt/handler"
	middleware "auth-jwt/midleware"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	godotenv.Load()

	// Koneksi DB
	// connStr := fmt.Sprintf("user=%s password=%s dbname=%s host=%s sslmode=disable",
	// 	os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"), os.Getenv("DB_HOST"))
	// db, _ := sql.Open("postgres", connStr)

	// test hash
	// pass := "rahasia123"
	// hash, _ := utils.HashPassword(pass)

	// fmt.Printf("Hash hasil generate: %s\n", hash)

	// Tes langsung
	// isMatch := utils.CheckPassword("rahasia123", hash)
	// fmt.Printf("Apakah match? %v\n", isMatch)

	// 1. Load Config
	cfg := config.LoadConfig()

	// 2. Susun DSN (ConnectionString) di sini
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBPort)

	// 3. Kirim string DSN ke database
	db := database.ConnectDB(dsn)

	authHandler := &handler.AuthHandler{DB: db}
	userHandler := &handler.UserHandler{DB: db}
	adminHandler := &handler.AdminHandler{DB: db}

	// Routes
	http.HandleFunc("/api/register", authHandler.Register)
	// http.HandleFunc("/api/login", authHandler.Login)
	http.HandleFunc("/api/login", authHandler.LoginHandler)

	// 2. Rute terproteksi (Harus punya token)
	// Kita bungkus handler-nya dengan middleware
	http.HandleFunc("/api/users", middleware.AuthMiddleware(userHandler.FetchAllUsers))
	http.HandleFunc("/api/my-profile", middleware.AuthMiddleware(userHandler.GetMyProfile))

	// Hanya user yang login DAN punya role admin yang bisa akses
	http.HandleFunc("/api/admin/dashboard",
		middleware.AuthMiddleware(
			middleware.AdminMiddleware(adminHandler.Dashboard),
		),
	)

	fmt.Println("Server Auth jalan di port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
