package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type UserProfile struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Role     string   `json:"role"`
	Skills   []string `json:"skills"` // Slice of string untuk menyimpan banyak skill
	IsActive bool     `json:"is_active"`
}

func main() {
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Menyiapkan data dengan array/slice
		user := UserProfile{
			ID:       1,
			Name:     "Abdul",
			Role:     "Backend Engineer",
			Skills:   []string{"Java", "Android SDK", "Golang", "Linux", "EMV SDK"},
			IsActive: true,
		}

		json.NewEncoder(w).Encode(user)
	})

	fmt.Println("Server running at http://localhost:8080/api/user")
	http.ListenAndServe(":8080", nil)
}
