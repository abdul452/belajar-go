package middleware

import (
	"auth-jwt/utils"
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Ambil header "Authorization"
		authHeader := r.Header.Get("Authorization")

		// 2. Cek formatnya: "Bearer <token>"
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Butuh Token (Format: Bearer <token>)", http.StatusUnauthorized)
			return
		}

		// 3. Ambil string tokennya saja
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 4. Validasi tokennya
		token, err := utils.ValidateToken(tokenString)
		if err != nil || !token.Valid {
			http.Error(w, "Token Palsu atau Sudah Kadaluarsa!", http.StatusUnauthorized)
			return
		}

		// 5. Jika lolos, lanjut ke handler yang dituju
		// next(w, r)

		// --- BAGIAN BARU: Ambil data dari Token ---
		claims, ok := token.Claims.(jwt.MapClaims)
		if ok && token.Valid {
			// 1. Cek User ID dengan aman
			valID, idOk := claims["user_id"]
			if !idOk || valID == nil {
				http.Error(w, "Data User ID tidak ditemukan dalam token", http.StatusUnauthorized)
				return
			}
			// Konversi float64 (standar JSON/JWT) ke int
			userID := int(valID.(float64))

			// 2. Cek Username dengan aman
			valUser, userOk := claims["username"].(string)
			if !userOk {
				http.Error(w, "Data Username tidak valid dalam token", http.StatusUnauthorized)
				return
			}

			// 3. Masukkan ke Context
			ctx := context.WithValue(r.Context(), "user_id", userID)
			ctx = context.WithValue(ctx, "username", valUser)

			next(w, r.WithContext(ctx))
		}
	}
}

func AdminMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Kita ambil role dari context (yang sudah diisi oleh AuthMiddleware sebelumnya)
		// Atau kita bongkar langsung dari token

		tokenString := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		token, _ := utils.ValidateToken(tokenString)
		claims := token.Claims.(jwt.MapClaims)

		// role := claims["role"].(string)
		role, ok := claims["role"].(string)
		if !ok {
			http.Error(w, "Role tidak ditemukan dalam token", http.StatusForbidden)
			return
		}

		if role != "admin" {
			http.Error(w, "Akses Ditolak: Anda bukan Admin!", http.StatusForbidden) // 403 Forbidden
			return
		}

		next(w, r)
	}
}
