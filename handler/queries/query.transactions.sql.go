package queries

import (
	"database/sql"
	"fmt"
	"time"
)

// Transaction merepresentasikan data transaksi dari tabel transactions.
type Transaction struct {
	ID     int
	UserID int
	Amount float64
	Date   time.Time
}

// SalesReportItem merepresentasikan baris laporan penjualan hasil gabungan beberapa tabel.
type SalesReportItem struct {
	TransactionID int
	CustomerName  string
	ProductName   string
	Quantity      int
	Subtotal      float64
	TotalAmount   float64
	Date          time.Time
}

// CreateTransaction menambahkan header transaksi baru ke tabel transactions.
func CreateTransaction(db *sql.DB, userID int, amount float64) (int64, error) {
	query := `
		INSERT INTO transactions (transaction_user_id, transaction_amount)
		VALUES (?, ?)
	`

	res, err := db.Exec(query, userID, amount)
	if err != nil {
		return 0, fmt.Errorf("gagal membuat transaksi: %v", err)
	}

	return res.LastInsertId()
}

// GetSalesReport mengambil laporan penjualan lengkap dari tabel transactions, transaction_details, products, dan users.
func GetSalesReport(db *sql.DB) ([]SalesReportItem, error) {
	query := `
		SELECT
			t.transaction_id,
			u.user_name,
			p.product_name,
			td.detail_quantity,
			td.detail_subtotal,
			t.transaction_amount,
			t.transaction_date
		FROM transactions t
		JOIN users u ON t.transaction_user_id = u.user_id
		JOIN transaction_details td ON t.transaction_id = td.detail_transaction_id
		JOIN products p ON td.detail_product_id = p.product_id
		ORDER BY t.transaction_date DESC, t.transaction_id DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil laporan penjualan: %v", err)
	}
	defer rows.Close()

	var report []SalesReportItem
	for rows.Next() {
		var item SalesReportItem
		if err := rows.Scan(
			&item.TransactionID,
			&item.CustomerName,
			&item.ProductName,
			&item.Quantity,
			&item.Subtotal,
			&item.TotalAmount,
			&item.Date,
		); err != nil {
			return nil, fmt.Errorf("gagal membaca baris laporan penjualan: %v", err)
		}
		report = append(report, item)
	}

	return report, rows.Err()
}
