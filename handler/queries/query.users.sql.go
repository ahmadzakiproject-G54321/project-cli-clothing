package queries

const (
	QuerySelectUsers  = "Select * from users"
	QueryInserttUsers = "Insert into users(user_name, user_email, user_password, user_role) values (?,?,?,?)"
	QueryUpdateUsers  = "Update users set user_name=?, user_email=?, user_password=?, user_role=? where user_id=?"
	QueryDeleteUsers  = "Delete from users where user_id=?"
)
