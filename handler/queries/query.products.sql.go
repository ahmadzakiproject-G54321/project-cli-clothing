package queries

import (
	"database/sql"
	"fmt"
)

// Product merepresentasikan data pakaian dari tabel products.
type Product struct {
	ID       int
	Name     string
	Category string
	Size     string
	Price    float64
	Stock    int
}

// AddProduct menambahkan produk pakaian baru ke tabel products.
func AddProduct(db *sql.DB, p Product) (int64, error) {
	query := `
		INSERT INTO products (product_name, product_category, product_size, product_price, product_stock)
		VALUES (?, ?, ?, ?, ?)
	`

	res, err := db.Exec(query, p.Name, p.Category, p.Size, p.Price, p.Stock)
	if err != nil {
		return 0, fmt.Errorf("gagal menambahkan produk: %v", err)
	}

	return res.LastInsertId()
}

// GetAllProducts mengambil seluruh data produk dari tabel products.
func GetAllProducts(db *sql.DB) ([]Product, error) {
	query := `
		SELECT product_id, product_name, product_category, product_size, product_price, product_stock
		FROM products
		ORDER BY product_id ASC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar produk: %v", err)
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Size, &p.Price, &p.Stock); err != nil {
			return nil, fmt.Errorf("gagal membaca data produk: %v", err)
		}
		products = append(products, p)
	}

	return products, rows.Err()
}

// GetProductByID mengambil satu data produk berdasarkan product_id.
func GetProductByID(db *sql.DB, productID int) (Product, error) {
	query := `
		SELECT product_id, product_name, product_category, product_size, product_price, product_stock
		FROM products
		WHERE product_id = ?
		LIMIT 1
	`

	var p Product
	err := db.QueryRow(query, productID).Scan(&p.ID, &p.Name, &p.Category, &p.Size, &p.Price, &p.Stock)
	if err != nil {
		if err == sql.ErrNoRows {
			return Product{}, fmt.Errorf("produk dengan ID %v tidak ditemukan", productID)
		}
		return Product{}, fmt.Errorf("gagal mengambil produk: %v", err)
	}

	return p, nil
}

// UpdateProduct memperbarui data produk pada tabel products berdasarkan product_id.
func UpdateProduct(db *sql.DB, p Product) error {
	query := `
		UPDATE products
		SET product_name = ?, product_category = ?, product_size = ?, product_price = ?, product_stock = ?
		WHERE product_id = ?
	`

	res, err := db.Exec(query, p.Name, p.Category, p.Size, p.Price, p.Stock, p.ID)
	if err != nil {
		return fmt.Errorf("gagal memperbarui produk: %v", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa hasil pembaruan produk: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("produk dengan ID %v tidak ditemukan atau tidak ada perubahan", p.ID)
	}

	return nil
}

// DeleteProduct menghapus produk dari tabel products berdasarkan product_id.
func DeleteProduct(db *sql.DB, productID int) error {
	query := `DELETE FROM products WHERE product_id = ?`

	res, err := db.Exec(query, productID)
	if err != nil {
		return fmt.Errorf("gagal menghapus produk (pastikan produk belum dipakai di transaksi): %v", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa hasil penghapusan produk: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("produk dengan ID %v tidak ditemukan", productID)
	}

	return nil
}

// ReduceProductStock mengurangi stok produk setelah transaksi pembelian berhasil.
func ReduceProductStock(db *sql.DB, productID int, quantity int) error {
	query := `
		UPDATE products
		SET product_stock = product_stock - ?
		WHERE product_id = ? AND product_stock >= ?
	`

	res, err := db.Exec(query, quantity, productID, quantity)
	if err != nil {
		return fmt.Errorf("gagal mengurangi stok produk: %v", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa hasil pengurangan stok: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("stok produk ID %v tidak mencukupi", productID)
	}

	return nil
}
