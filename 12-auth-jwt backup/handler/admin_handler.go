package handler

import (
	"auth-jwt/utils"
	"database/sql"
	"net/http"
)

type AdminHandler struct {
	DB *sql.DB
}

func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	// Di sini kita bisa yakin bahwa user sudah login dan punya role admin
	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(map[string]string{
	// 	"message": "Selamat datang di Dashboard Admin!",
	// })
	utils.RespondWithJSON(w, 200, "Selamat datang di Dashboard Admin!", nil)
}
