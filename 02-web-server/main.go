package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Menentukan rute (endpoint)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "<h1>Halo Abdul!</h1><p>Ini adalah Web Server pertama kamu di Linux VM.</p>")
	})

	fmt.Println("Server berjalan di http://localhost:8080")

	// Menjalankan server di port 8080
	http.ListenAndServe(":8080", nil)
}
