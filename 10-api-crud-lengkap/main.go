package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

var db *sql.DB

func main() {
	var err error
	connStr := "user=abdul password=takasitau dbname=belajar_go_db host=localhost sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/api/v1/users", handleUsers)

	fmt.Println("Server CRUD jalan di http://localhost:8080/api/v1/users")
	http.ListenAndServe(":8080", nil)
}

func handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case "GET":
		// READ ambil semua data
		rows, _ := db.Query("SELECT id, name, role FROM users ORDER BY id ASC")
		var users []User
		for rows.Next() {
			var u User
			rows.Scan(&u.ID, &u.Name, &u.Role)
			users = append(users, u)
		}
		json.NewEncoder(w).Encode(users)
	case "POST":
		// CREATE tambah data baru
		var u User
		json.NewDecoder(r.Body).Decode(&u) // Ambil data dari body json
		err := db.QueryRow("INSERT INTO users (name, role) VALUES ($1, $2) RETURNING id", u.Name, u.Role).Scan(&u.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(u)
	case "PUT":
		// UPDATE ubah data berdasarkan id
		id := r.URL.Query().Get("id")
		var u User
		json.NewDecoder(r.Body).Decode(&u)
		_, err := db.Exec("UPDATE users SET name=$1, role=$2 WHERE id=$3", u.Name, u.Role, id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// json.NewEncoder(w).Encode(u)
		fmt.Fprintf(w, `{"message": "User updated successfully"}`)
	case "DELETE":
		// DELETE hapus data berdasarkan id
		id := r.URL.Query().Get("id")
		_, err := db.Exec("DELETE FROM users WHERE id=$1", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// w.WriteHeader(http.StatusNoContent) // 204 No Content
		fmt.Fprintf(w, `{"message": "User deleted successfully"}`)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
