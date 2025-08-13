package main

import (
	"gorm_tutorial/connection"
	"gorm_tutorial/models"
	"log"
	"time"
)

func main() {

	db := connection.ConnectDB()
	if err := db.AutoMigrate(models.User{}, models.Order{}, models.Product{}); err != nil {
		panic(err)
	}

	product1 := models.Product{Name: "Prod1", Price: 12.345}
	product2 := models.Product{Name: "Prod2", Price: 15.678}
	product3 := models.Product{Name: "Prod3", Price: 20.123}

	if err := db.Create(&[]models.Product{product1, product2, product3}).Error; err != nil {
		panic(err)
	}

	user1 := models.User{
		Name:  "Puneet",
		Email: "puneetvishnoi@gmail.com",
		Orders: []models.Order{
			{
				CreatedAt: time.Now(),
				Products:  []models.Product{product1, product2, product3},
			},
		},
	}

	err := db.Create(&user1).Error
	if err != nil {
		log.Fatalf("error inserting user")
	}
	// ✅ Print confirmation
	for _, order := range user1.Orders {
		log.Printf("Order ID: %d", order.Id)
		for _, p := range order.Products {
			log.Println("✅ Product in Order:", p.Name)
		}
	}

	var user models.User

	// Re-fetch user with Orders and Products
	err = db.Preload("Orders.Products").First(&user, "email = ?", "puneetvishnoi@gmail.com").Error
	if err != nil {
		log.Fatalf("error fetching user: %v", err)
	}

	// ✅ Check if the user has orders
	if len(user.Orders) > 0 {
		firstOrder := user.Orders[0]

		// 📦 New products to be appended
		product4 := models.Product{Name: "Prod4", Price: 19.145}
		product5 := models.Product{Name: "Prod5", Price: 55.345}

		// Create new products in DB
		if err := db.Create(&[]models.Product{product4, product5}).Error; err != nil {
			log.Fatalf("error inserting new products: %v", err)
		}

		// 🔗 Associate new products with the first order
		if err := db.Model(&firstOrder).Association("Products").Append(&product4, &product5); err != nil {
			log.Fatalf("error associating products to order: %v", err)
		}

		// 🧾 Optional: Reload the updated user
		err = db.Preload("Orders.Products").First(&user, user.Id).Error
		if err != nil {
			log.Fatalf("error reloading user: %v", err)
		}

		// ✅ Print confirmation
		for _, order := range user.Orders {
			log.Printf("Order ID: %d", order.Id)
			for _, p := range order.Products {
				log.Printf("Product in Order: %s with Price: %.2f", p.Name, p.Price)
			}
		}
	} else {
		log.Println("User has no orders.")
	}

	// 1. Fetch existing user by email
	err = db.First(&user, "email = ?", "puneetvishnoi@gmail.com").Error
	if err != nil {
		log.Fatalf("user not found: %v", err)
	}

	// 2. Create new products (or fetch existing)
	product6 := models.Product{Name: "Prod6"}
	product7 := models.Product{Name: "Prod7"}

	// Create products in DB
	if err := db.Create(&[]models.Product{product6, product7}).Error; err != nil {
		log.Fatalf("error creating new products: %v", err)
	}

	// 3. Create new order associated with user and products
	newOrder := models.Order{
		UserId:    user.Id,
		CreatedAt: time.Now(),
		Products:  []models.Product{product6, product7},
	}

	// 4. Save new order to DB
	if err := db.Create(&newOrder).Error; err != nil {
		log.Fatalf("error creating new order: %v", err)
	}

	log.Printf("New order created with ID: %d for user ID: %d", newOrder.Id, user.Id)

	db.Preload("Orders.Products").First(&user, user.Id)

	for _, order := range user.Orders {
		log.Printf("Order ID: %d", order.Id)
		for _, p := range order.Products {
			log.Printf("Product in Order: %s with Price: %.2f", p.Name, p.Price)
		}
	}

}
