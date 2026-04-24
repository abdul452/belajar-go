package handler

import (
	"api-clean/model"
	"api-clean/repository"
	"encoding/json"
	"net/http"
	"strconv"
)

type UserHandler struct {
	Repo *repository.UserRepository
}

// Response standar agar format API seragam
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (h *UserHandler) HandleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")

	switch r.Method {
	// case "GET":
	// 	// users, err := h.Repo.FetchAll()
	// 	// if err != nil {
	// 	// 	http.Error(w, err.Error(), 500)
	// 	// 	return
	// 	// }
	// 	// json.NewEncoder(w).Encode(users)
	// 	// Ambil parameter dari URL
	// 	nameFilter := r.URL.Query().Get("name")
	// 	roleFilter := r.URL.Query().Get("role")

	// 	// Panggil repo dengan filter tersebut
	// 	users, err := h.Repo.FetchAll(nameFilter, roleFilter)
	// 	if err != nil {
	// 		respondWithError(w, http.StatusInternalServerError, "Gagal mengambil data")
	// 		return
	// 	}
	// 	respondWithJSON(w, http.StatusOK, users)

	case "GET":
		name := r.URL.Query().Get("name")
		role := r.URL.Query().Get("role")

		// Ambil limit & page dari URL, kasih default kalau kosong
		limitStr := r.URL.Query().Get("limit")
		pageStr := r.URL.Query().Get("page")

		limit, _ := strconv.Atoi(limitStr)
		if limit <= 0 {
			limit = 10
		} // Default 10 data

		page, _ := strconv.Atoi(pageStr)
		if page <= 0 {
			page = 1
		} // Default halaman 1

		// Hitung offset: (page - 1) * limit
		offset := (page - 1) * limit

		users, err := h.Repo.FetchAll(name, role, limit, offset)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		respondWithJSON(w, http.StatusOK, users)
	case "POST":
		var u model.User
		// Cek apakah JSON yang dikirim user valid
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			respondWithError(w, http.StatusBadRequest, "Format JSON tidak valid")
			return
		}

		// DISINI VALIDASINYA
		if err := u.Validate(); err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Jalankan simpan ke DB
		if err := h.Repo.Store(&u); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Gagal menyimpan ke database")
			return
		}
		respondWithJSON(w, http.StatusCreated, u)

	case "PUT":
		var u model.User
		json.NewDecoder(r.Body).Decode(&u)
		if err := h.Repo.Update(id, u); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Write([]byte(`{"message": "Update Berhasil"}`))

	case "DELETE":
		id := r.URL.Query().Get("id")
		if id == "" {
			respondWithError(w, http.StatusBadRequest, "ID wajib diisi")
			return
		}

		if err := h.Repo.Delete(id); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Gagal menghapus data")
			return
		}
		respondWithJSON(w, http.StatusOK, map[string]string{"message": "Berhasil dihapus"})
	}
}
