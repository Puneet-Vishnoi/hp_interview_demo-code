package connection

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	dsn := "user=myuser password=xyz host=localhost port=5432 dbname=mydb"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("error connecting db")
	}

	DB, err := db.DB()
	if err != nil {
		log.Fatal("error connecting db")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxIdleTime(15 * time.Minute)

	return db
}
