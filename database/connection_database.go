package database

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// LoadDB memuat konfigurasi dari file .env dan membuka koneksi ke database MySQL.
func LoadDB() (*sql.DB, error) {

	// Muat variabel lingkungan dari file .env
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file: ", err.Error())
		return nil, err
	}

	// Buka koneksi ke database menggunakan DSN dari environment variable
	db, err := sql.Open("mysql", os.Getenv("MYSQL_DSN"))
	if err != nil {
		fmt.Println("Error opening database: ",err.Error())
		return nil, err
	}

	// Verifikasi bahwa database aktif dan dapat dijangkau
	err = db.Ping()
	if err != nil {
		fmt.Println("Error connecting to database: ",err.Error())
		return nil, err
	}

	fmt.Println("Successfuly connected to database")
	return db, nil
}