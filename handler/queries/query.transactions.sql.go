package queries

const (
	QuerySelectTransactions = "Select * from transactions"
	QueryInserttTransactions = "Insert into transactions(transaction_user_id, transaction_amount) values (?,?)"
	QueryUpdateTransactions  = "Update transactions set transaction_user_id=?, transaction_amount=? where transaction_id=?"
	QueryDeleteTransactions  = "Delete from transactions where transaction_id=?"
)