package utils

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Fungsi hash MD5 sesuai permintaanmu
func GetMD5Hash(text string) string {
	hash := md5.Sum([]byte(text))
	return hex.EncodeToString(hash[:])
}

// Fungsi buat gelang akses (Token)
// func GenerateToken(userID int, username string) (string, error) {
// 	secret := os.Getenv("JWT_SECRET")
// 	claims := jwt.MapClaims{
// 		"user_id":  userID,
// 		"username": username,
// 		"exp":      time.Now().Add(time.Hour * 24).Unix(),
// 	}

// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
// 	return token.SignedString([]byte(secret))
// }

func GenerateToken(userID int, username string, role string) (string, error) { // Tambah parameter role
	secret := os.Getenv("JWT_SECRET")
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"role":     role, // Titipkan role di sini
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// Fungsi untuk validasi token (opsional, bisa dipakai di middleware nanti)
func ValidateToken(tokenString string) (*jwt.Token, error) {
	secret := os.Getenv("JWT_SECRET")

	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Pastikan metode algoritma yang dipakai sesuai (HS256)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode signing tidak valid")
		}
		return []byte(secret), nil
	})
}
