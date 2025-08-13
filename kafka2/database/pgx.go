package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v4"
)

func Connection() {
	dsn := "postgres://user:password@localhost:5432/dbmyname"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := pgx.Connect(ctx, dsn)

	if err != nil {
		log.Fatal("error is etablishing connection: ", err.Error())
		return
	}
	defer db.Close(ctx)

	err = db.Ping(ctx)

	if err != nil {
		log.Fatal("error is etablishing connection: ", err.Error())
		return
	}

	createQuery := `CREATE TABLE students(
		id SERIAL PRIMARY KEY,
		name TEXT,
		email TEXT NOT NULL UNIQUE,
		marks INT NOT NULL
	)`
	_, err = db.Exec(ctx, createQuery)
	if err != nil {
		log.Fatal("error is creating table: ", err.Error())
		return
	}

	intertQuery := `INSERT INTO students (name, email, marks) 
	VALUES ('puneet', 'pv@gmail.com', 90)
	ON CONFLICT (email) DO UPDATE 
	SET 
    name = EXCLUDED.name,
    marks = EXCLUDED.marks;
	`

	_, err = db.Exec(ctx, intertQuery)
	if err != nil {
		log.Fatal("error is creating table: ", err.Error())
		return
	}

	query := `SELECT name, email, SUM(marks) as total_marks FROM students GROUP BY name, email`
	rows, err := db.Query(ctx, query)
	if err != nil {
		log.Fatal("error is querys rows: ", err.Error())
		return
	}

	for rows.Next() {
		var name, email string
		var total_marks int

		err := rows.Scan(&name, &email, &total_marks)
		if err != nil {
			log.Fatal("error is scanning rows: ", err.Error())
		}

		fmt.Printf("name= %s, email= %s total_marks= %d\n", name, email, total_marks)
	}

	if rows.Err() != nil {
		log.Fatal("students rows iteration error: ", rows.Err())
	}

	defer rows.Close()
}
