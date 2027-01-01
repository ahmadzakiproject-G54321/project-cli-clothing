package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

// ConnectDB membuka koneksi ke database MySQL/MariaDB db_cli_clothing pada localhost:3306.
// Konfigurasi user, password, host, port, dan nama database dapat disesuaikan melalui environment variable.
func ConnectDB() (*sql.DB, error) {
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASS", "")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "db_cli_clothing")

	dsn := fmt.Sprintf("%v:%v@tcp(%v:%v)/%v?parseTime=true", dbUser, dbPass, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %v", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("gagal terhubung ke database MySQL: %v", err)
	}

	return db, nil
}

// getEnv mengambil nilai environment variable atau mengembalikan nilai default jika kosong.
func getEnv(key string, defaultValue string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	return val
}
