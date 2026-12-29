package main

import (
	"fmt"
	"project-cli-clothing/database"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	db, err := database.LoadDB()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer db.Close()

	//Select Data
	rows, err := db.Query("Select * from users")
	if err != nil || rows.Err() != nil{
		fmt.Println(err.Error())
		return
	}

	defer rows.Close()

	for rows.Next() {
		var (
			user_id                                         int
			user_name, user_email, user_password, user_role, user_created_at string
		)

		err = rows.Scan(&user_id, &user_name, &user_email, &user_password, &user_role, &user_created_at)
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		fmt.Println(user_id, user_name, user_email, user_password, user_role)
	}
}
