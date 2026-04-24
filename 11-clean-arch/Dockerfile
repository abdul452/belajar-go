# Tahap 1: Build (Membangun Binari)
# Ubah baris ini
FROM docker.io/library/golang:1.22-alpine AS builder
# FROM golang:1.22-alpine AS builder

# Set folder kerja di dalam container
WORKDIR /app

# Copy file dependency dulu agar proses build lebih cepat (caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh file project
COPY . .

# Build aplikasi menjadi file binari bernama 'server'
RUN go build -o server main.go

# Tahap 2: Runtime (Membuat Image yang sangat ringan)
# FROM alpine:latest
FROM docker.io/library/alpine:latest

WORKDIR /root/

# Copy hasil build dari tahap sebelumnya
COPY --from=builder /app/server .
# Copy file .env agar container punya konfigurasi (opsional, bisa lewat env var)
COPY .env .

# Expose port yang digunakan aplikasi
EXPOSE 8080

# Jalankan aplikasi
CMD ["./server"]