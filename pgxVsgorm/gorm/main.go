package main

import (
	"fmt"
	"log"
	"test123/connection"
	model "test123/model/gormModel"
	"time"

	"gorm.io/gorm"
)

func main() {
	db := connection.Connectgorm()

	if err := db.AutoMigrate(&model.User{}, &model.Order{}, &model.Product{}); err != nil {
		log.Fatal("error creating migrating schema")
	}
	db.Transaction(func(tx *gorm.DB) error {
		tx.Begin()
		tx.Rollback()
		tx.Commit()
		return nil
	})

	user := model.User{
		Name:  "Puneet",
		Email: "puneetvishnoi@gmail.com",
	}

	err := db.Create(&user).Error
	if err != nil {
		log.Fatal("error creating user table")
	}

	order := model.Order{
		UserID:    user.ID,
		CreatedAt: time.Now(),
	}
	err = db.Create(&order).Error
	if err != nil {
		log.Fatal("error creating user_order table")
	}

	prod1 := model.Product{
		Name:  "chocolate",
		Price: 30.55,
	}

	err = db.Create(&prod1).Error
	if err != nil {
		log.Fatal("error creating prod")
	}

	err = db.Model(&order).Association("Products").Append(&prod1)
	if err != nil {
		log.Fatalf("error associating product to order: %v", err)
	}

	var myUser model.User
	err = db.Preload("Orders.Products").First(&myUser, "email = ?", "puneetvishnoi@gmail.com").Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// User not found, handle accordingly
			log.Printf("No user found with email: %s\n", "puneetvishnoi@gmail.com")
			return // Or you could send a response to the client, e.g., in an API
		}
		// Other errors
		log.Fatalf("Error fetching user: %v", err)
	}

	for _, order := range myUser.Orders {
		fmt.Printf("order id=%d, userId=%d, CreatedAt=%s\n", order.ID, order.UserID, order.CreatedAt.Format(time.RFC3339))
		for _, prod := range order.Products {
			fmt.Println(prod.Name, " ", prod.Price)
		}
	}

	var users []model.User
	page := 1                                // Current page
	pageSize := 5                            // Number of records per page
	filterName := ""                         // Example filter for user name (could be provided from a request)
	filterEmail := "puneetvishnoi@gmail.com" // Example filter for user email

	err = db.Preload("Orders.Products").
		Where("email = ?", filterEmail).          // Filtering by email
		Where("name LIKE ?", "%"+filterName+"%"). // Filtering by name (optional)
		Limit(pageSize).
		Offset((page - 1) * pageSize). // Pagination (skip records for the page)
		Find(&users).Error
	if err != nil {
		log.Fatalf("Error fetching users with pagination: %v", err)
	}

	var orders []model.Order
	userID := 1 // Example userID

	err = db.Preload("Products").
		Where("user_id = ?", userID).  // Filter by user ID
		Limit(pageSize).               // Limit number of records
		Offset((page - 1) * pageSize). // Skip records for pagination
		Find(&orders).Error

	if err != nil {
		log.Fatalf("Error fetching orders with pagination: %v", err)
	}

	for _, order := range orders {
		fmt.Printf("Order ID: %d, Created At: %s\n", order.ID, order.CreatedAt.Format(time.RFC3339))
		for _, prod := range order.Products {
			fmt.Println("  Product:", prod.Name, "Price:", prod.Price)
		}
	}

	// Update User
	err = db.Model(&model.User{}).Where("email = ?", "puneetvishnoi@gmail.com").Updates(model.User{
		Name:  "Updated Name",
		Email: "updated_email@gmail.com",
	}).Error

	if err != nil {
		log.Fatalf("Error updating user: %v", err)
	}

	// Update Product Price
	err = db.Model(&model.Product{}).Where("name = ?", "Product: chocolate").Update("price", 49.99).Error
	if err != nil {
		log.Fatalf("Error updating product: %v", err)
	}

	// Update Order (changing user or date)
	err = db.Model(&model.Order{}).Where("id = ?", order.ID).Updates(model.Order{
		UserID:    user.ID,
		CreatedAt: time.Now(),
	}).Error
	if err != nil {
		log.Fatalf("Error updating order: %v", err)
	}

	// Delete a User (Soft Delete with GORM)
	err = db.Where("email = ?", "puneetvishnoi@gmail.com").Delete(&model.User{}).Error
	if err != nil {
		log.Fatalf("Error deleting user: %v", err)
	}
	// Note: You are using gorm.DeletedAt — this enables soft deletes by default. GORM will mark the record as deleted but not remove it from the database.

	// To permanently delete (hard delete), use Unscoped():
	err = db.Unscoped().Where("email = ?", "puneetvishnoi@gmail.com").Delete(&model.User{}).Error

	// // Delete an Order
	// err = db.Where("id = ?", order.ID).Delete(&model.Order{}).Error
	// if err != nil {
	// 	log.Fatalf("Error deleting order: %v", err)
	// }

	// Remove Product from Order (Many-to-Many)
	var order1 model.Order
	db.Preload("Products").First(&order1, order.ID)

	var product model.Product
	db.First(&product, "name = ?", "Product: chocolate")

	err = db.Model(&order1).Association("Products").Delete(&product)
	if err != nil {
		log.Fatalf("Error removing product from order: %v", err)
	}

	// Delete a Product
	err = db.Where("name = ?", "Product: chocolate").Delete(&model.Product{}).Error
	if err != nil {
		log.Fatalf("Error deleting product: %v", err)
	}

	// Delete a Order
	err = db.Model(&model.Order{}).Where("user_id = ?", userID).Delete(&model.Order{}).Error
	// or
	// Delete all orders by a specific user
	if err := db.Where("user_id = ?", userID).Delete(&model.Order{}).Error; err != nil {
		log.Fatalf("Error deleting orders for user ID %d: %v", userID, err)
	}

	//or
	err = db.Delete(&model.Order{}, order.ID).Error
	if err !=nil{
		 log.Fatalf("Error deleting orders for user ID %d: %v", userID, err)

	}

	// or 
	err = db.Delete(&order).Error


}
