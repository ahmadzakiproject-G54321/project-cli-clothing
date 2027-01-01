package handler

import (
	"bufio"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"text/tabwriter"
	"os"

	"project-cli-clothing/handler/queries"
)

// Login meminta input email dan password lalu memverifikasi akun ke tabel users.
func Login(db *sql.DB, reader *bufio.Reader) (queries.User, error) {
	fmt.Println("\n=== LOGIN ===")
	email := readInput(reader, "Email: ")
	password := readInput(reader, "Password: ")

	return queries.LoginUser(db, email, password)
}

// Register mendaftarkan akun baru dengan role customer ke tabel users.
func Register(db *sql.DB, reader *bufio.Reader) error {
	fmt.Println("\n=== REGISTER CUSTOMER ===")
	name := readInput(reader, "Nama: ")
	email := readInput(reader, "Email: ")
	password := readInput(reader, "Password: ")

	id, err := queries.RegisterUser(db, name, email, password)
	if err != nil {
		return err
	}

	fmt.Printf("Registrasi berhasil dengan ID pengguna: %v\n", id)
	return nil
}

// AdminMenu menampilkan menu khusus pengguna dengan role admin sesuai flowchart.
func AdminMenu(db *sql.DB, reader *bufio.Reader, user queries.User) {
	for {
		fmt.Printf("\n=== MENU ADMIN (%v) ===\n", user.Name)
		fmt.Println("1. List Products")
		fmt.Println("2. Add Products")
		fmt.Println("3. Edit Products")
		fmt.Println("4. Remove Product")
		fmt.Println("5. Report Sales")
		fmt.Println("6. Logout")
		pilihan := readInput(reader, "Pilih menu: ")

		switch pilihan {
		case "1":
			if err := showProducts(db); err != nil {
				fmt.Printf("Gagal menampilkan produk: %v\n", err)
			}
		case "2":
			if err := showProducts(db); err != nil {
				fmt.Printf("Gagal menampilkan produk: %v\n", err)
				continue
			}
			if err := addProductFlow(db, reader); err != nil {
				fmt.Printf("Gagal menambah produk: %v\n", err)
			}
		case "3":
			if err := showProducts(db); err != nil {
				fmt.Printf("Gagal menampilkan produk: %v\n", err)
				continue
			}
			if err := editProductFlow(db, reader); err != nil {
				fmt.Printf("Gagal mengedit produk: %v\n", err)
			}
		case "4":
			if err := showProducts(db); err != nil {
				fmt.Printf("Gagal menampilkan produk: %v\n", err)
				continue
			}
			if err := removeProductFlow(db, reader); err != nil {
				fmt.Printf("Gagal menghapus produk: %v\n", err)
			}
		case "5":
			if err := showSalesReport(db); err != nil {
				fmt.Printf("Gagal menampilkan laporan penjualan: %v\n", err)
			}
		case "6":
			fmt.Println("Logout berhasil. Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// CustomerMenu menampilkan menu khusus pengguna dengan role customer sesuai flowchart.
func CustomerMenu(db *sql.DB, reader *bufio.Reader, user queries.User) {
	for {
		fmt.Printf("\n=== MENU CUSTOMER (%v) ===\n", user.Name)
		fmt.Println("1. List Products")
		fmt.Println("2. Buy Clothing")
		fmt.Println("3. Logout")
		pilihan := readInput(reader, "Pilih menu: ")

		switch pilihan {
		case "1":
			if err := showProducts(db); err != nil {
				fmt.Printf("Gagal menampilkan produk: %v\n", err)
			}
		case "2":
			buyClothingFlow(db, reader, user)
		case "3":
			fmt.Println("Logout berhasil. Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

// addProductFlow meminta input data produk baru dari admin lalu menyimpannya ke database.
func addProductFlow(db *sql.DB, reader *bufio.Reader) error {
	fmt.Println("\n=== ADD PRODUCTS ===")
	name := readInput(reader, "Nama produk: ")
	category := readInput(reader, "Kategori: ")
	size := readInput(reader, "Ukuran (misal S/M/L/XL): ")

	priceStr := readInput(reader, "Harga: ")
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		return fmt.Errorf("format harga tidak valid: %v", err)
	}

	stockStr := readInput(reader, "Stok: ")
	stock, err := strconv.Atoi(stockStr)
	if err != nil {
		return fmt.Errorf("format stok tidak valid: %v", err)
	}

	product := queries.Product{
		Name:     name,
		Category: category,
		Size:     size,
		Price:    price,
		Stock:    stock,
	}

	id, err := queries.AddProduct(db, product)
	if err != nil {
		return err
	}

	fmt.Printf("Produk '%v' berhasil ditambahkan dengan ID: %v\n", product.Name, id)
	return nil
}

// editProductFlow meminta ID produk dan data baru untuk diperbarui di database.
func editProductFlow(db *sql.DB, reader *bufio.Reader) error {
	fmt.Println("\n=== EDIT PRODUCTS ===")
	idStr := readInput(reader, "Masukkan ID produk yang ingin diedit: ")
	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("format ID produk tidak valid: %v", err)
	}

	existing, err := queries.GetProductByID(db, productID)
	if err != nil {
		return err
	}

	name := readInput(reader, fmt.Sprintf("Nama produk baru [%v]: ", existing.Name))
	if name == "" {
		name = existing.Name
	}

	category := readInput(reader, fmt.Sprintf("Kategori baru [%v]: ", existing.Category))
	if category == "" {
		category = existing.Category
	}

	size := readInput(reader, fmt.Sprintf("Ukuran baru [%v]: ", existing.Size))
	if size == "" {
		size = existing.Size
	}

	price := existing.Price
	priceStr := readInput(reader, fmt.Sprintf("Harga baru [%v]: ", existing.Price))
	if priceStr != "" {
		parsedPrice, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			return fmt.Errorf("format harga tidak valid: %v", err)
		}
		price = parsedPrice
	}

	stock := existing.Stock
	stockStr := readInput(reader, fmt.Sprintf("Stok baru [%v]: ", existing.Stock))
	if stockStr != "" {
		parsedStock, err := strconv.Atoi(stockStr)
		if err != nil {
			return fmt.Errorf("format stok tidak valid: %v", err)
		}
		stock = parsedStock
	}

	updated := queries.Product{
		ID:       existing.ID,
		Name:     name,
		Category: category,
		Size:     size,
		Price:    price,
		Stock:    stock,
	}

	if err := queries.UpdateProduct(db, updated); err != nil {
		return err
	}

	fmt.Printf("Produk ID %v berhasil diperbarui.\n", updated.ID)
	return nil
}

// removeProductFlow meminta ID produk yang akan dihapus dari database.
func removeProductFlow(db *sql.DB, reader *bufio.Reader) error {
	fmt.Println("\n=== REMOVE PRODUCTS ===")
	idStr := readInput(reader, "Masukkan ID produk yang ingin dihapus: ")
	productID, err := strconv.Atoi(idStr)
	if err != nil {
		return fmt.Errorf("format ID produk tidak valid: %v", err)
	}

	if err := queries.DeleteProduct(db, productID); err != nil {
		return err
	}

	fmt.Printf("Produk ID %v berhasil dihapus.\n", productID)
	return nil
}

// buyClothingFlow menjalankan alur pembelian customer:
// List Products -> Input Products -> Cek Stok -> Transaksi -> Cetak Struk/Report.
func buyClothingFlow(db *sql.DB, reader *bufio.Reader, user queries.User) {
	for {
		if err := showProducts(db); err != nil {
			fmt.Printf("Gagal menampilkan produk: %v\n", err)
			return
		}

		fmt.Println("\n=== BUY CLOTHING ===")
		idStr := readInput(reader, "Masukkan ID produk yang ingin dibeli (0 untuk batal): ")
		if idStr == "0" {
			return
		}

		productID, err := strconv.Atoi(idStr)
		if err != nil {
			fmt.Printf("Format ID produk tidak valid: %v\n", err)
			continue
		}

		product, err := queries.GetProductByID(db, productID)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}

		qtyStr := readInput(reader, "Masukkan jumlah pembelian: ")
		qty, err := strconv.Atoi(qtyStr)
		if err != nil || qty <= 0 {
			fmt.Println("Jumlah pembelian harus berupa angka lebih dari 0.")
			continue
		}

		// Validasi kecukupan stok sesuai flowchart.
		if product.Stock < qty {
			fmt.Printf("Peringatan: Stok kurang! Stok tersedia untuk '%v' hanya %v.\n", product.Name, product.Stock)
			continue
		}

		subtotal := product.Price * float64(qty)

		txID, err := queries.CreateTransaction(db, user.ID, subtotal)
		if err != nil {
			fmt.Printf("Gagal membuat transaksi: %v\n", err)
			return
		}

		detail := queries.TransactionDetail{
			TransactionID: int(txID),
			ProductID:     product.ID,
			Quantity:      qty,
			Subtotal:      subtotal,
		}
		if _, err := queries.CreateTransactionDetail(db, detail); err != nil {
			fmt.Printf("Gagal menyimpan detail transaksi: %v\n", err)
			return
		}

		if err := queries.ReduceProductStock(db, product.ID, qty); err != nil {
			fmt.Printf("Gagal memperbarui stok produk: %v\n", err)
			return
		}

		// Cetak Struk/Report setelah transaksi berhasil.
		fmt.Println("\n=== STRUK / REPORT PEMBELIAN ===")
		fmt.Printf("ID Transaksi : %v\n", txID)
		fmt.Printf("Customer     : %v\n", user.Name)
		fmt.Printf("Produk       : %v (%v)\n", product.Name, product.Size)
		fmt.Printf("Harga Satuan : %v\n", product.Price)
		fmt.Printf("Jumlah       : %v\n", qty)
		fmt.Printf("Total Bayar  : %v\n", subtotal)
		fmt.Println("================================")
		return
	}
}

// showProducts menampilkan seluruh produk pakaian yang tersimpan di database dalam format tabel.
func showProducts(db *sql.DB) error {
	products, err := queries.GetAllProducts(db)
	if err != nil {
		return err
	}

	fmt.Println("\n=== LIST PRODUCTS ===")
	if len(products) == 0 {
		fmt.Println("Belum ada produk di database.")
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.Debug)
	fmt.Fprintln(writer, "ID\tNama Produk\tKategori\tUkuran\tHarga\tStok\t")
	fmt.Fprintln(writer, "---\t-----------\t--------\t------\t-----\t----\t")
	for _, p := range products {
		fmt.Fprintf(
			writer,
			"%v\t%v\t%v\t%v\t%v\t%v\t\n",
			p.ID, p.Name, p.Category, p.Size, p.Price, p.Stock,
		)
	}
	writer.Flush()

	return nil
}

// showSalesReport menampilkan laporan penjualan seluruh transaksi untuk admin.
func showSalesReport(db *sql.DB) error {
	report, err := queries.GetSalesReport(db)
	if err != nil {
		return err
	}

	fmt.Println("\n=== SALES REPORT ===")
	if len(report) == 0 {
		fmt.Println("Belum ada data transaksi penjualan.")
		return nil
	}

	var grandTotal float64
	for _, r := range report {
		fmt.Printf(
			"TX ID: %v | Tanggal: %v | Customer: %v | Produk: %v | Qty: %v | Subtotal: %v\n",
			r.TransactionID,
			r.Date.Format("2006-01-02 15:04:05"),
			r.CustomerName,
			r.ProductName,
			r.Quantity,
			r.Subtotal,
		)
		grandTotal += r.Subtotal
	}
	fmt.Printf("Total Pendapatan: %v\n", grandTotal)
	return nil
}

// readInput membaca satu baris input dari terminal dan menghapus spasi di awal/akhir.
func readInput(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
