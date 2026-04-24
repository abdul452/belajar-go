package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	url := "http://localhost:8080/api/v1/users"
	totalRequest := 1000 // Silakan ganti jumlahnya sesuai keberanian

	var wg sync.WaitGroup
	var successCount int
	var errorCount int
	var mu sync.Mutex // Untuk menghindari 'race condition' saat update variabel count

	fmt.Printf("Mulai menembak %d request ke %s...\n", totalRequest, url)

	// Catat waktu mulai
	startTime := time.Now()

	for i := 1; i <= totalRequest; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			jsonBody := []byte(fmt.Sprintf(`{"name": "Spam User %d", "role": "Bot"}`, id))
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))

			// Gunakan Mutex agar penambahan angka tidak tabrakan
			mu.Lock()
			if err != nil {
				errorCount++
				fmt.Printf("Bot %d gagal\n", id)
			} else {
				successCount++
				resp.Body.Close()
				fmt.Printf("Bot %d selesai\n", id)
			}
			mu.Unlock()

		}(i)
	}

	wg.Wait()

	// Hitung total durasi
	duration := time.Since(startTime)

	fmt.Println("\n--- HASIL PENEMBAKAN ---")
	fmt.Printf("Total Request : %d\n", totalRequest)
	fmt.Printf("Sukses        : %d\n", successCount)
	fmt.Printf("Gagal         : %d\n", errorCount)
	fmt.Printf("Waktu Total   : %v\n", duration)
	fmt.Printf("Rata-rata/req : %v\n", duration/time.Duration(totalRequest))
}
