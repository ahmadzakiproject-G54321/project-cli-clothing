package queries

import (
	"database/sql"
	"fmt"
)

// User merepresentasikan data pengguna dari tabel users.
type User struct {
	ID       int
	Name     string
	Email    string
	Password string
	Role     string
}

// LoginUser mencari pengguna berdasarkan email dan password pada tabel users.
func LoginUser(db *sql.DB, email string, password string) (User, error) {
	query := `
		SELECT user_id, user_name, user_email, user_password, user_role
		FROM users
		WHERE user_email = ? AND user_password = ?
		LIMIT 1
	`

	var u User
	err := db.QueryRow(query, email, password).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Role,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return User{}, fmt.Errorf("email atau password tidak sesuai")
		}
		return User{}, fmt.Errorf("gagal menjalankan query login: %v", err)
	}

	return u, nil
}

// RegisterUser menambahkan akun customer baru ke tabel users.
func RegisterUser(db *sql.DB, name string, email string, password string) (int64, error) {
	query := `
		INSERT INTO users (user_name, user_email, user_password, user_role)
		VALUES (?, ?, ?, 'customer')
	`

	res, err := db.Exec(query, name, email, password)
	if err != nil {
		return 0, fmt.Errorf("gagal mendaftarkan pengguna: %v", err)
	}

	return res.LastInsertId()
}
