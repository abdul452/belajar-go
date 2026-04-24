package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// wrapper untuk semua response API kita
type WebResponse struct {
	Code    int         `json:"code"`
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"` // interface{} artinya bisa diisi tipe data apa saja
}

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	http.HandleFunc("/api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		users := []User{
			{ID: 1, Name: "Abdul"},
			{ID: 2, Name: "Budi"},
		}

		// bungkus data ke dalam format standard response
		response := WebResponse{
			Code:    200,
			Status:  "OK",
			Message: "Success fetch all users",
			Data:    users,
		}

		json.NewEncoder(w).Encode(response)
	})

	fmt.Println("Standard API running at :8080")
	http.ListenAndServe(":8080", nil)
}
