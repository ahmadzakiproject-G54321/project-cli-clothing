package main

import (
	"project-cli-clothing/database"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := database.LoadDB()
	if err != nil {
		return
	}
	defer db.Close()
}