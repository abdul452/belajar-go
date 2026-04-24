package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func ConnectDB() *sql.DB {
	// Masukkan kredensial yang sama seperti sebelumnya
	// connStr := "user=abdul password=takasitau dbname=belajar_go_db host=localhost sslmode=disable"

	// db, err := sql.Open("postgres", connStr)
	// if err != nil {
	// 	log.Fatal("Gagal konek database:", err)
	// }
	// Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Ambil data dari .env
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")
	host := os.Getenv("DB_HOST")

	connStr := fmt.Sprintf("user=%s password=%s dbname=%s host=%s sslmode=disable", user, pass, name, host)

	db, err := sql.Open("postgres", connStr)

	err = db.Ping()
	if err != nil {
		log.Fatal("Database tidak merespon:", err)
	}

	fmt.Println("Koneksi Database Berhasil!")
	return db
}
