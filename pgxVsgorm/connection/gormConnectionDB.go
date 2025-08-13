package connection

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connectgorm() *gorm.DB {
	dsn := "user=myuser password=mypass host=localhost port=9000 dbname=mydb sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("error connecting DB")
	}

	DB, err := db.DB()
	if err != nil {
		log.Fatal("error connecting DB")
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)
	DB.SetConnMaxIdleTime(5 * time.Minute)

	err = DB.Ping()
	if err != nil {
		log.Fatal("error pinging DB")
	}

	return db

}
