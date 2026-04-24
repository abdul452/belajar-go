package main

import (
	"api-clean/config" // Import config database kamu
	"api-clean/handler"
	"api-clean/repository"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	// 1. Buat atau buka file log (nama file: server.log)
	// os.O_APPEND: nambahin log di bawahnya (nggak nimpa)
	// os.O_CREATE: bikin file kalau belum ada
	// os.O_WRONLY: cuma buat nulis
	file, err := os.OpenFile("server.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal("Gagal membuat file log:", err)
	}

	// 2. Set output log ke dua tempat: Terminal DAN File
	// MultiWriter ini ibarat "colokan cabang" untuk log kamu
	multi := io.MultiWriter(os.Stdout, file)
	log.SetOutput(multi)
	// 1. Ambil koneksi dari package config
	db := config.ConnectDB()
	defer db.Close()

	// 2. Rakit layer seperti tadi
	userRepo := &repository.UserRepository{DB: db}
	userHandler := &handler.UserHandler{Repo: userRepo}
	// Di main.go, bagian registrasi rute ubah jadi:
	usersHandler := http.HandlerFunc(userHandler.HandleUsers)
	http.Handle("/api/v1/users", handler.LoggingMiddleware(usersHandler))

	// 3. Daftarkan rute
	// http.HandleFunc("/api/v1/users", userHandler.HandleUsers)

	fmt.Println("Server Clean Architecture jalan di :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server gagal jalan: ", err)
	}
}
