package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser    string
	DBPass    string
	DBName    string
	DBHost    string
	DBPort    string
	JWTSecret string
}

func LoadConfig() *Config {
	// Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("File .env tidak ditemukan, pastikan file ada!")
	}

	conf := &Config{
		DBUser:    os.Getenv("DB_USER"),
		DBPass:    os.Getenv("DB_PASSWORD"),
		DBName:    os.Getenv("DB_NAME"),
		DBHost:    os.Getenv("DB_HOST"),
		DBPort:    os.Getenv("DB_PORT"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		// DBUser:    getEnv("DB_USER", "default_user"), // ini kalau mau kasih default value, tapi mendingan pakai error saja kalau kosong
		// DBPass:    getEnv("DB_PASSWORD", "default_pass"),
		// DBName:    getEnv("DB_NAME", "default_db"),
		// DBHost:    getEnv("DB_HOST", "localhost"),
		// DBPort:    getEnv("DB_PORT", "5432"),
		// JWTSecret: getEnv("JWT_SECRET", "default_secret"),
	}

	// VALIDASI: Jangan biarkan aplikasi jalan kalau variabel penting kosong
	if conf.DBUser == "" || conf.DBPass == "" || conf.DBName == "" {
		log.Fatal("Konfigurasi Database tidak lengkap di .env!")
	}

	return conf
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
