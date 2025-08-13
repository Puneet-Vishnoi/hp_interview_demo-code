package gormModel

import (
	"errors"
	"math"
	"net/mail"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        int     `gorm:"primaryKey"`
	Name      string  `gorm:"not null"`
	Email     string  `gorm:"unique;index"`
	Orders    []Order `gorm:"foreignKey:UserID"`
	DeletedAt gorm.DeletedAt
}

func (u *User) BeforeCreate(db *gorm.DB) error {
	if len(u.Name) == 0 {
		return errors.New("Please Provide the user anme")
	}
	u.Name = "Mr. " + u.Name

	if _, err := mail.ParseAddress(u.Email); err != nil {
		return errors.New("invalid email address")
	}
	return nil
}

func (u *User) BeforeUpdate(db *gorm.DB) error {
	if len(u.Name) == 0 {
		return errors.New("Please Provide the user anme")
	}
	u.Name = "Mr. " + u.Name

	if _, err := mail.ParseAddress(u.Email); err != nil {
		return errors.New("invalid email address")
	}
	return nil
}

type Order struct {
	ID        int       `gorm:"primaryKey"`
	Products  []Product `gorm:"many2many:order_products"`
	UserID    int
	CreatedAt time.Time
}

type Product struct {
	ID     int     `gorm:"primaryKey"`
	Name   string  `gorm:"not null"`
	Orders []Order `gorm:"many2many:order_products"`
	Price  float64 `gorm:"not null;type:decimal(10,2)"`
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

func (p *Product) BeforeUpdate(db *gorm.DB) error {
	// Ensure price is >= 0
	if p.Price <= 0.0 {
		return errors.New("product price must be greater than 0")
	}

	// Round the price to two decimal places
	p.Price = math.Round(p.Price*100) / 100

	p.Name = "Product: " + p.Name
	return nil
}
