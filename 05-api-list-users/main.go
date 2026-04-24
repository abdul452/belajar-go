package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type UserProfile struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

func main() {
	http.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		// Membuat Slice (List) yang berisi banyak UserProfile
		users := []UserProfile{
			{ID: 1, Name: "Abdul", Role: "Backend Engineer"},
			{ID: 2, Name: "Budi", Role: "Android Developer"},
			{ID: 3, Name: "Siti", Role: "UI/UX Designer"},
		}

		// Mengirimkan seluruh list sebagai JSON
		json.NewEncoder(w).Encode(users)
	})

	fmt.Println("Server running at http://localhost:8080/api/users")
	http.ListenAndServe(":8080", nil)
}
