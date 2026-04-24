package repository

import (
	"api-clean/model"
	"database/sql"
	"fmt"
	"log"
)

type UserRepository struct {
	DB *sql.DB
}

// func (r *UserRepository) FetchAll() ([]model.User, error) {
// 	rows, err := r.DB.Query("SELECT id, name, role FROM users ORDER BY id ASC")
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var users []model.User
// 	for rows.Next() {
// 		var u model.User
// 		rows.Scan(&u.ID, &u.Name, &u.Role)
// 		users = append(users, u)
// 	}
// 	return users, nil
// }

// func (r *UserRepository) FetchAll(name string, role string) ([]model.User, error) {
// 	// Query dasar
// 	query := "SELECT id, name, role FROM users WHERE 1=1"
// 	var args []interface{}
// 	argCounter := 1

// 	// Jika ada parameter name, tambahkan ke query
// 	if name != "" {
// 		query += fmt.Sprintf(" AND name ILIKE $%d", argCounter) // ILIKE agar case-insensitive (Postgres)
// 		args = append(args, "%"+name+"%")
// 		argCounter++
// 	}

// 	// Jika ada parameter role, tambahkan ke query
// 	if role != "" {
// 		query += fmt.Sprintf(" AND role = $%d", argCounter)
// 		args = append(args, role)
// 		argCounter++
// 	}

// 	query += " ORDER BY id ASC"

// 	rows, err := r.DB.Query(query, args...)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var users []model.User
// 	for rows.Next() {
// 		var u model.User
// 		if err := rows.Scan(&u.ID, &u.Name, &u.Role); err != nil {
// 			return nil, err
// 		}
// 		users = append(users, u)
// 	}
// 	return users, nil
// }

func (r *UserRepository) FetchAll(name, role string, limit, offset int) ([]model.User, error) {
	query := "SELECT id, name, role FROM users WHERE 1=1"
	var args []interface{}
	argCounter := 1

	// Filter (Kode yang sebelumnya)
	if name != "" {
		query += fmt.Sprintf(" AND name ILIKE $%d", argCounter)
		args = append(args, "%"+name+"%")
		argCounter++
	}
	if role != "" {
		query += fmt.Sprintf(" AND role = $%d", argCounter)
		args = append(args, role)
		argCounter++
	}

	// Tambahkan LIMIT dan OFFSET
	query += fmt.Sprintf(" ORDER BY id ASC LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
	args = append(args, limit, offset)

	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		rows.Scan(&u.ID, &u.Name, &u.Role)
		users = append(users, u)
	}
	return users, nil
}

// CREATE
func (r *UserRepository) Store(u *model.User) error {
	query := "INSERT INTO users (name, role) VALUES ($1, $2) RETURNING id"
	return r.DB.QueryRow(query, u.Name, u.Role).Scan(&u.ID)
}

// UPDATE
func (r *UserRepository) Update(id string, u model.User) error {
	query := "UPDATE users SET name=$1, role=$2 WHERE id=$3"
	_, err := r.DB.Exec(query, u.Name, u.Role, id)
	return err
}

// DELETE
// func (r *UserRepository) Delete(id string) error {
// 	query := "DELETE FROM users WHERE id=$1"
// 	_, err := r.DB.Exec(query, id) // Baris yang kamu tanyakan tadi
// 	return err
// }

func (r *UserRepository) Delete(id string) error {
	query := "DELETE FROM users WHERE id=$1"
	result, err := r.DB.Exec(query, id)
	if err != nil {
		log.Printf("ERROR Repository Delete: %v", err) // Catat di terminal server
		return err
	}

	// Cek apakah ada baris yang benar-benar terhapus
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("user dengan ID %s tidak ditemukan", id)
	}

	return nil
}
