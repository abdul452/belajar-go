package model

import "fmt"

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// Validate mengecek apakah data user layak simpan
func (u *User) Validate() error {
	if u.Name == "" {
		return fmt.Errorf("nama tidak boleh kosong")
	}
	if len(u.Name) < 3 {
		return fmt.Errorf("nama minimal 3 karakter")
	}
	if u.Role == "" {
		return fmt.Errorf("role wajib diisi")
	}
	return nil
}
