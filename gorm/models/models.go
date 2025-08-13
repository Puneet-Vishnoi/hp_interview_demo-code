package models

import (
	"errors"
	"math"
	"time"

	"gorm.io/gorm"
)

type User struct {
	Id        int            `gorm:"primaryKey"`
	Name      string         `gorm:"not null"`
	Email     string         `gorm:"unique"`
	Orders    []Order        `gorm:"foreignKey:UserID"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.Name = "Mr. " + u.Name
	return nil
}

type Order struct {
	Id        int       `gorm:"primaryKey"`
	Products  []Product `gorm:"many2many:order_products"`
	UserId    int
	CreatedAt time.Time
}

type Product struct {
	Id    int     `gorm:"primaryKey"`
	Name  string  `gorm:"not null"`
	Price float64 `gorm:"not null;"`
	Order []Order `gorm:"many2many:order_products"`
}

func (p *Product) BeforeCreate(db *gorm.DB) error {
	// Ensure price is >= 0
	if p.Price <= 0.0 {
		return errors.New("product price must be greater than 0")
	}

	// Round the price to two decimal places
	p.Price = math.Round(p.Price*100) / 100

	p.Name = "Product: " + p.Name
	return nil
}
