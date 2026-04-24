package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" // Driver postgres
)

func main() {
	// Ganti sesuai setup kamu tadi
	connStr := "user=abdul password=takasitau dbname=belajar_go_db host=localhost sslmode=disable"

	// Membuka koneksi
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close() // Pastikan koneksi ditutup saat program selesai

	// Tes koneksi apakah benar-benar nyambung
	err = db.Ping()
	if err != nil {
		log.Fatal("Gagal nyambung ke database:", err)
	}

	fmt.Println("Mantap! Go berhasil terkoneksi ke PostgreSQL.")

	// 1. Data yang mau kita masukkan
	newName := "Abdul Programmer"
	newRole := "Golang Backend"

	// 2. Query SQL dengan "RETURNING id" untuk mengambil ID yang baru digenerate
	query := `INSERT INTO users (name, role) VALUES ($1, $2) RETURNING id`

	var lastInsertId int
	// Kita gunakan QueryRow karena kita mengharapkan ada satu baris data (ID) yang kembali
	err = db.QueryRow(query, newName, newRole).Scan(&lastInsertId)

	if err != nil {
		log.Fatal("Gagal insert data:", err)
	}

	fmt.Printf("Berhasil simpan user! ID baru adalah: %d\n", lastInsertId)
}
