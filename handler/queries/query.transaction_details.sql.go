package queries

import (
	"database/sql"
	"fmt"
)

// TransactionDetail merepresentasikan rincian barang dari tabel transaction_details.
type TransactionDetail struct {
	ID            int
	TransactionID int
	ProductID     int
	Quantity      int
	Subtotal      float64
}

// CreateTransactionDetail menambahkan rincian barang transaksi ke tabel transaction_details.
func CreateTransactionDetail(db *sql.DB, detail TransactionDetail) (int64, error) {
	query := `
		INSERT INTO transaction_details (detail_transaction_id, detail_product_id, detail_quantity, detail_subtotal)
		VALUES (?, ?, ?, ?)
	`

	res, err := db.Exec(query, detail.TransactionID, detail.ProductID, detail.Quantity, detail.Subtotal)
	if err != nil {
		return 0, fmt.Errorf("gagal menambahkan detail transaksi: %v", err)
	}

	return res.LastInsertId()
}
