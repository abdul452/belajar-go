package model

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"` // omitempty agar password tidak ikut tampil saat GET
}
