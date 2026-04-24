package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Struct untuk mendefinisikan struktur data JSON
type UserProfile struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	IsActive bool   `json:"is_active"`
}

func main() {
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		// Set header agar browser/aplikasi tahu ini adalah data JSON
		w.Header().Set("Content-Type", "application/json")

		// Data dummy
		user := UserProfile{
			ID:       1,
			Name:     "Abdul",
			Role:     "Backend Engineer",
			IsActive: true,
		}

		// Mengubah struct Go menjadi format JSON (Marshalling)
		json.NewEncoder(w).Encode(user)
	})

	fmt.Println("API berjalan di http://localhost:8080/api/user")
	http.ListenAndServe(":8080", nil)
}
