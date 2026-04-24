package handler

import (
	"auth-jwt/utils"
	"database/sql"
	"net/http"
)

type UserHandler struct {
	DB *sql.DB
}

// Model sederhana untuk response
type UserResponse struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func (h *UserHandler) FetchAllUsers(w http.ResponseWriter, r *http.Request) {
	// Query ambil data dari tabel users
	rows, err := h.DB.Query("SELECT id, name, username, role FROM users")
	if err != nil {
		// http.Error(w, "Gagal ambil data: "+err.Error(), http.StatusInternalServerError)
		utils.RespondWithJSON(w, 500, "Gagal ambil data", nil)
		return
	}
	defer rows.Close()

	var users []UserResponse
	for rows.Next() {
		var u UserResponse
		rows.Scan(&u.ID, &u.Name, &u.Username, &u.Role)
		users = append(users, u)
	}

	// Kirim response JSON
	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(users)
	utils.RespondWithJSON(w, 200, "Data pengguna berhasil dimuat", users)
}

// func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
// 	// Ambil "bisikan" dari Middleware lewat Context
// 	userID := r.Context().Value("user_id").(int)
// 	username := r.Context().Value("username").(string)

// 	// Sekarang kamu bisa query spesifik user tersebut
// 	var u UserResponse
// 	query := "SELECT id, name, username, role FROM users WHERE id = $1"
// 	err := h.DB.QueryRow(query, userID).Scan(&u.ID, &u.Name, &u.Username, &u.Role)

// 	if err != nil {
// 		http.Error(w, "User tidak ditemukan", http.StatusNotFound)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(map[string]interface{}{
// 		"message": "Halo " + username + ", ini profil kamu",
// 		"data":    u,
// 	})
// }

func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int)

	var u UserResponse
	query := "SELECT id, name, username, role FROM users WHERE id = $1"
	err := h.DB.QueryRow(query, userID).Scan(&u.ID, &u.Name, &u.Username, &u.Role)

	if err != nil {
		// Dulu: http.Error(w, "User tidak ditemukan", 404)
		utils.RespondWithJSON(w, 404, "User tidak ditemukan", nil)
		return
	}

	// Dulu: json.NewEncoder(w).Encode(u)
	utils.RespondWithJSON(w, 200, "Profil berhasil dimuat", u)
}
