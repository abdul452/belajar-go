package handler

import (
	"auth-jwt/utils" // Sesuaikan dengan nama module di go.mod
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

type AuthHandler struct {
	DB *sql.DB
}

// 1. Fungsi REGISTER
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Role     string `json:"role"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	// cek apakah username sudah ada
	var exists bool
	err := h.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username=$1)", input.Username).Scan(&exists)
	if err != nil {
		log.Printf("Error database saat cek username: %v", err)
		utils.RespondWithJSON(w, 500, "Gagal cek username", nil)
		return
	}
	if exists {
		utils.RespondWithJSON(w, 400, "Username sudah terdaftar", input.Username)
		return
	}

	// Hash password sebelum disimpan
	// hashedPassword := utils.GetMD5Hash(input.Password)
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		utils.RespondWithJSON(w, 500, "Gagal hash password", nil)
		return
	}

	query := "INSERT INTO users (name, role, username, password) VALUES ($1, $2, $3, $4)"
	_, err = h.DB.Exec(query, input.Name, input.Role, input.Username, hashedPassword)

	if err != nil {
		// http.Error(w, "Gagal daftar: "+err.Error(), http.StatusInternalServerError)
		utils.RespondWithJSON(w, 500, "Gagal daftar", nil)
		return
	}

	// w.Write([]byte("Pendaftaran Berhasil!"))
	utils.RespondWithJSON(w, 200, "Pendaftaran Berhasil!", input.Name)
}

// 2. Fungsi LOGIN
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&input)

	hashedInput := utils.GetMD5Hash(input.Password)

	var id int
	var dbUsername string
	var dbRole string
	query := "SELECT id, username, role FROM users WHERE username=$1 AND password=$2"
	err := h.DB.QueryRow(query, input.Username, hashedInput).Scan(&id, &dbUsername, &dbRole) // Ambil role juga

	if err != nil {
		// http.Error(w, "Username atau Password salah", http.StatusUnauthorized)
		utils.RespondWithJSON(w, 404, "Username atau Password salah", nil)
		return
	}

	token, _ := utils.GenerateToken(id, dbUsername, dbRole) // Titipkan role saat buat token
	// json.NewEncoder(w).Encode(map[string]string{"token": token})
	utils.RespondWithJSON(w, 200, "Login berhasil", map[string]string{"token": token})
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil data login dari request
	var loginReq struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&loginReq)

	// 2. Ambil user dari database (Query SELECT * FROM users WHERE username = ?)
	var id int
	var dbUsername string
	var dbRole string
	var dbPassword string
	query := "SELECT id, username, role, password FROM users WHERE username=$1"
	err := h.DB.QueryRow(query, loginReq.Username).Scan(&id, &dbUsername, &dbRole, &dbPassword) // Ambil role juga

	if err != nil {
		// http.Error(w, "Username atau Password salah", http.StatusUnauthorized)
		log.Printf("DEBUG: Database error saat cari user %s: %v", loginReq.Username, err)
		utils.RespondWithJSON(w, 404, "Username atau Password salah", nil)
		return
	}
	// log.Printf("DEBUG: User ditemukan: %s", dbUsername)
	// log.Printf("DEBUG: Hash di DB: %s", dbPassword)            // Ingat, ini hash, bukan plain text!
	// log.Printf("DEBUG: Input password: %s", loginReq.Password) // HAPUS LOG INI SEBELUM PRODUCTION!

	// 3. GUNAKAN CHECKPASSWORD DI SINI
	isValid := utils.CheckPassword(loginReq.Password, dbPassword)
	// log.Printf("DEBUG: Hasil CheckPassword: %v", isValid)

	if !isValid {
		utils.RespondWithJSON(w, 401, "Password salah", nil)
		return
	}

	// 4. Jika valid, buat JWT Token
	token, _ := utils.GenerateToken(id, dbUsername, dbRole) // Titipkan role saat buat token

	// Kirim token ke user
	utils.RespondWithJSON(w, 200, "Login berhasil", map[string]string{"token": token})
}
