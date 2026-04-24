package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword mengubah plain password jadi string yang aman
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12) // 14 adalah cost (semakin tinggi semakin aman tapi lambat)
	// 10: Sangat cepat, cukup aman untuk aplikasi web umum.
	// 12: Titik "sweet spot" antara keamanan tinggi dan kecepatan yang masih masuk akal (biasanya memakan waktu ~100-200ms).
	// 14+: Biasanya dipakai untuk sistem dengan tingkat kerahasiaan tinggi (seperti sistem perbankan atau kripto) yang bisa mentoleransi latency tinggi.

	return string(bytes), err
}

// CheckPassword membandingkan plain password dengan hash di DB
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
