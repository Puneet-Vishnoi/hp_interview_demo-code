package pgxModel

import "time"

type User struct {
	ID     int
	Name   string
	Email  string
	Orders []Order
}

type Order struct {
	ID        int
	Products  []Product
	CreatedAt time.Time
	UserID    int
}

type Product struct {
	ID    int
	Name  string
	Price float64
}
