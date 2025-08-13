package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

func connectionInit() {
	dsn := "postgres://user:password@localhost:5432/testDb" // ✅ Use correct port for PostgreSQL (default is 5432)
	ctx := context.Background()

	// // Set up connection pool config
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal("Error parsing config:", err)
	}

	// ✅ Optional: Customize pool settings before connecting
	config.MaxConns = 10
	config.MinConns = 2
	config.MaxConnIdleTime = 5 * time.Minute

	db, err := pgxpool.ConnectConfig(ctx, config)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
	defer db.Close()

	// db, err := pgx.Connect(ctx, dsn)
	// if err != nil {
	// 	log.Fatal("DB connection error:", err)
	// }
	// defer db.Close(ctx)

	// Ping the database
	if err = db.Ping(ctx); err != nil {
		log.Fatal("DB ping failed:", err)
	}

	// Create departments table
	_, err = db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS departments (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL
		)`)
	if err != nil {
		log.Println("Error creating departments table:", err)
	}

	// Create students table
	cmdTag, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS students (
			roll_no SERIAL PRIMARY KEY,
			name TEXT,
			class TEXT,
			subject TEXT,
			marks INT,
			department_id INT REFERENCES departments(id)
		)`)
	if err != nil {
		log.Println("Error creating students table:", err)
	}

	cmdTag.Delete()

	// Query and display all students
	fmt.Println("All Students:")
	rows, err := db.Query(ctx, "SELECT roll_no, name, class, subject, marks, department_id FROM students")
	if err != nil {
		log.Println("Error querying students:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var rollNumber, marks, departmentID int
		var name, class, subject string

		if err := rows.Scan(&rollNumber, &name, &class, &subject, &marks, &departmentID); err != nil {
			log.Println("Scan error:", err)
			continue
		}
		fmt.Printf("Roll No: %d | Name: %s | Class: %s | Subject: %s | Marks: %d | Dept ID: %d\n",
			rollNumber, name, class, subject, marks, departmentID)
	}
	if rows.Err() != nil {
		log.Println("Student rows iteration error:", rows.Err())
	}

	// Join query to count number of students per department
	fmt.Println("\nStudent Count by Department:")
	joinQuery := `
		SELECT 
			students.department_id, 
			COUNT(*) AS number_of_students 
		FROM 
			students 
		JOIN 
			departments ON students.department_id = departments.id 
		GROUP BY 
			students.department_id
	`
	joinRows, err := db.Query(ctx, joinQuery)
	if err != nil {
		log.Println("Error executing join query:", err)
		return
	}
	defer joinRows.Close()

	for joinRows.Next() {
		var departmentID, studentCount int
		if err := joinRows.Scan(&departmentID, &studentCount); err != nil {
			log.Println("Join row scan error:", err)
			continue
		}
		fmt.Printf("Department ID: %d | Number of Students: %d\n", departmentID, studentCount)
	}
	if joinRows.Err() != nil {
		log.Println("Join rows iteration error:", joinRows.Err())
	}

	// DB: You have two tables, students and marks.
	//         Write an SQL query to select  Name , RollNo from student table and sum of marks of 3 subjects from marks table for every student.

	aggregateQuery := `
		SELECT name, roll_no, SUM(marks)
		FROM (
			SELECT 
				s.name, 
				s.roll_no, 
				m.marks, 
				ROW_NUMBER() OVER (PARTITION BY s.roll_no ORDER BY m.marks DESC) AS rank
			FROM students s
			JOIN marks m ON m.roll_no = s.roll_no
		) ranked
		WHERE rank <= 3
		GROUP BY name, roll_no;
	`

	aggegateRows, err := db.Query(ctx, aggregateQuery)
	if err != nil {
		log.Println("Error executing aggregate query:", err)
		return
	}

	for aggegateRows.Next() {
		var name string
		var rollNO, marks int

		err := aggegateRows.Scan(&name, &rollNO, &marks)
		if err != nil {
			log.Println("Join row scan error:", err)
			continue
		}
		fmt.Printf("Name: %s | RollNo: %d| Marks\n", name, rollNO, marks)
	}

	if aggegateRows.Err() != nil {
		log.Println("join rows iteration err:", aggegateRows.Err())
	}
}

// Employees with Maximum Salary per Department

// SELECT e.*
// FROM employees e
// JOIN (
//     SELECT department, MAX(COALESCE(salary, 0)) AS max_salary
//     FROM employees
//     GROUP BY department
// ) m ON e.department = m.department AND e.salary = m.max_salary;


// Using Window Function (RANK() or ROW_NUMBER())

// SELECT *
// FROM (
//     SELECT *,
//            RANK() OVER (
//                PARTITION BY department
//                ORDER BY COALESCE(salary, 0) DESC
//            ) AS salary_rank
//     FROM employees
// ) ranked_employees
// WHERE salary_rank = 1;


