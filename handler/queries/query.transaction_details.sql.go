package queries

const (
	QuerySelectTransaction_details  = "Select * from transaction_details"
	QueryInserttTransaction_details = "Insert into transaction_details(detail_transaction_id, detail_product_id, detail_quantity, detail_subtotal) values (?,?,?,?)"
	QueryUpdateTransaction_details  = "Update transaction_details set detail_transaction_id=?, detail_product_id=?, detail_quantity = ?, detail_subtotal = ? where detail_id=?"
	QueryDeleteTransaction_details  = "Delete from transaction_details where detail_id=?"
)
