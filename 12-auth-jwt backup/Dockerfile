# 1. Gunakan image dasar Go versi terbaru
# FROM golang:1.22-alpine
FROM docker.io/library/golang:1.22-alpine

# 2. Set folder kerja di dalam container
WORKDIR /app

# 3. Copy file go.mod dan go.sum duluan (agar build lebih cepat)
COPY go.mod go.sum ./
RUN go mod download

# 4. Copy semua file project kita ke dalam container
COPY . .

# 5. Build aplikasi kita jadi file binary bernama "main"
RUN go build -o main .

# 6. Buka port 8080 agar bisa diakses dari luar
EXPOSE 8080

# 7. Perintah untuk menjalankan aplikasi
CMD ["./main"]