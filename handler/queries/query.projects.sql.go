package queries

const (
	QuerySelectProjects  = "Select * from projects"
	QueryInsertProjects = "Insert into products(product_name, product_category, product_size, product_price, product_stock) values (?,?,?,?,?)"
	QueryUpdateProjects  = "Update products set product_name=?, product_category=?, product_size = ?, product_price = ?, product_stock = ? where product_id=?"
	QueryDeleteProjects  = "Delete from products where product_id=?"
)
