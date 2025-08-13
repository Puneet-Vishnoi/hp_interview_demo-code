package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v4"
)

func Connection(ctx context.Context) *pgx.Conn {
	// dsn := "postgres://user:password@localhost:post/db_name"
	dsn := "postgres://postgres:postgres@localhost:5432/student_db"

	db, err := pgx.Connect(ctx, dsn)

	if err != nil {
		log.Fatal("error connecting db")
	}
	var one int
	if err = db.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		log.Fatal("Error pining db")
	}

	return db
}
