package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type WebResponse struct {
	Code   int         `json:"code"`
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
}

func main() {
	// ENDPOINT 1: Mengambil Data User
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := WebResponse{
			Code:   200,
			Status: "OK",
			Data:   map[string]string{"name": "Abdul", "role": "Backend"},
		}
		json.NewEncoder(w).Encode(response)
	})

	// ENDPOINT 2: Cek Kesehatan Server (Health Check)
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		response := WebResponse{
			Code:   200,
			Status: "UP",
			Data:   nil, // Data boleh kosong (nil)
		}
		json.NewEncoder(w).Encode(response)
	})

	fmt.Println("Server jalan! Coba akses /api/user dan /api/health")
	http.ListenAndServe(":8080", nil)
}
