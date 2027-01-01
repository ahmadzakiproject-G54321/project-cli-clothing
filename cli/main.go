package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"project-cli-clothing/database"
	"project-cli-clothing/handler"
)

// main merupakan titik masuk aplikasi CLI toko pakaian sesuai alur flowchart.
// Cara menjalankan di PowerShell: go run main.go (dari folder cli/) atau go run cli/main.go (dari root proyek).
func main() {
	db, err := database.ConnectDB()
	if err != nil {
		fmt.Printf("Koneksi Error: %v\n", err)
		return
	}
	defer db.Close()

	fmt.Println("Terhubung ke database db_cli_clothing.")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=== CLI CLOTHING ===")
		fmt.Println("1. Login")
		fmt.Println("2. Register")
		fmt.Print("Pilih menu: ")

		pilihan, _ := reader.ReadString('\n')
		pilihan = strings.TrimSpace(pilihan)

		switch pilihan {
		case "1":
			user, err := handler.Login(db, reader)
			if err != nil {
				fmt.Printf("Kredensial tidak valid: %v\n", err)
				continue
			}

			fmt.Printf("Login berhasil. Selamat datang, %v (role: %v)\n", user.Name, user.Role)
			if user.Role == "admin" {
				handler.AdminMenu(db, reader, user)
			} else {
				handler.CustomerMenu(db, reader, user)
			}
			// Sesuai flowchart: Logout langsung menuju End.
			return
		case "2":
			if err := handler.Register(db, reader); err != nil {
				fmt.Printf("Register gagal: %v\n", err)
			}
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
