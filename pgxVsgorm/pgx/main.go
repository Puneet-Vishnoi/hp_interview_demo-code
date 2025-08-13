package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"test123/connection"
	model "test123/model/pgxModel"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db := connection.ConnectPgx()
	defer db.Close()
	createUserTable := `CREATE TABLE IF NOT EXISTS users (
		id INT PRIMARY KEY,
		name VARCHAR(50) NOT NULL,
		email VARCHAR(50) UNIQUE
	)`
	_, err := db.Exec(ctx, createUserTable)

	if err != nil {
		log.Fatal("error creating the table")
	}

	createOrderTable := `CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`

	_, err = db.Exec(ctx, createOrderTable)

	// Create the "product" table with auto-incremented primary key
	createProductTable := `CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(50) NOT NULL,
		price DECIMAL (10, 2) NOT NULL
	)`

	_, err = db.Exec(ctx, createProductTable)

	// Create the "order_product" table with many-to-many relationship
	createOrderProduct := `CREATE TABLE IF NOT EXISTS order_products (
		order_id INT,
    product_id INT,
		FOREIGN KEY (order_id) REFERENCES  orders(id) ON DELETE CASCADE,
		FOREIGN KEY (product_id) REFERENCES  products(id) ON DELETE CASCADE,
		PRIMARY KEY (order_id, product_id)
	)`

	_, err = db.Exec(ctx, createOrderProduct)

	var user_id int = 2
	_, err = db.Exec(ctx, `INSERT INTO users (
		id, name, email
	) Values ($1, $2, $3) ON CONFLICT (id) DO UPDATE
	SET 
		name = EXCLUDED.name,
		email = EXCLUDED.email
	
	`, user_id, "puneet", "punnetvis@gmail.com")

	if err != nil {
		log.Fatalf("Error inserting into users table: %v", err)
	}

	var order_id int
	err = db.QueryRow(ctx, `INSERT INTO orders (
		user_id, created_at
	) VALUES ($1, $2) RETURNING id`, user_id, time.Now()).Scan(&order_id)

	if err != nil {
		log.Fatalf("Error inserting into orders table: %v", err)
	}

	var product_id int
	err = db.QueryRow(ctx, `INSERT INTO products (
	name, price
	) VALUES ($1, $2) RETURNING id`, "chocolate", 30.89).Scan(&product_id)

	if err != nil {
		log.Fatalf("Error inserting into products table: %v", err)
	}

	_, err = db.Exec(ctx, `INSERT INTO order_products (order_id, product_id) VALUES($1, $2)`, order_id, product_id)
	if err != nil {
		log.Fatalf("Error inserting into order_products table: %v", err)
	}

}

func GetUserWithOrdersAndProducts(ctx context.Context, db *pgxpool.Pool, userID int) (model.User, error) {
	var user model.User

	// 1. Query user info
	err := db.QueryRow(ctx, `SELECT id, name, email FROM users WHERE id = $1`, userID).
		Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		if err == pgx.ErrNoRows{
			return user, errors.New("no user found")
		}
		return user, err
	}

	// 2. Query orders of this user
	rows, err := db.Query(ctx, `SELECT id, created_at FROM orders WHERE user_id = $1`, userID)
	if err != nil {
		if err == pgx.ErrNoRows{
			return user, errors.New("user_order not found")
		}
		return user, err
	}
	defer rows.Close()

	for rows.Next() {
		var order model.Order
		err := rows.Scan(&order.ID, &order.CreatedAt)
		if err != nil {
			return user, err
		}

		// 3. Query products for each order
		productRows, err := db.Query(ctx, `
			SELECT p.id, p.name, p.price 
			FROM products p
			JOIN order_products op ON p.id = op.product_id
			WHERE op.order_id = $1`, order.ID)
		if err != nil {
			return user, err
		}

		for productRows.Next() {
			var product model.Product
			err := productRows.Scan(&product.ID, &product.Name, &product.Price)
			if err != nil {
				productRows.Close()
				return user, err
			}
			order.Products = append(order.Products, product)
		}
		productRows.Close()

		user.Orders = append(user.Orders, order)
	}

	return user, nil

}

func UpdateAndDelete(ctx context.Context, db *pgxpool.Pool, userID int, orderID int, productID int) {

	// 7. Update user
	_, err := db.Exec(ctx, `
		UPDATE users SET name = $1, email = $2 WHERE id = $3
	`, "Updated Name", "updated_email@gmail.com", userID)
	if err != nil {
		log.Fatalf("Error updating user: %v", err)
	}
	fmt.Println("User updated")

	// 8. Update product
	_, err = db.Exec(ctx, `
		UPDATE products SET price = $1 WHERE name = $2
	`, 49.99, "chocolate")
	if err != nil {
		log.Fatalf("Error updating product: %v", err)
	}
	fmt.Println("Product updated")

	// 9. Update order
	_, err = db.Exec(ctx, `
		UPDATE orders SET created_at = $1 WHERE id = $2
	`, time.Now(), orderID)
	if err != nil {
		log.Fatalf("Error updating order: %v", err)
	}
	fmt.Println("Order updated")

	// 10. Remove product from order
	_, err = db.Exec(ctx, `
		DELETE FROM order_products WHERE order_id = $1 AND product_id = $2
	`, orderID, productID)
	if err != nil {
		log.Fatalf("Error removing product from order: %v", err)
	}
	fmt.Println("Product removed from order")

	// 11. Delete order
	_, err = db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
	if err != nil {
		log.Fatalf("Error deleting order: %v", err)
	}
	fmt.Println("Order deleted")

	// 12. Delete product
	_, err = db.Exec(ctx, `DELETE FROM products WHERE id = $1`, productID)
	if err != nil {
		log.Fatalf("Error deleting product: %v", err)
	}
	fmt.Println("Product deleted")

	// 13. Delete user
	_, err = db.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	if err != nil {
		log.Fatalf("Error deleting user: %v", err)
	}
	fmt.Println("User deleted")
}
