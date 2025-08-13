package repo

import (
	"context"

	"github.com/Puneet-Vishnoi/testing/model"
	"github.com/jackc/pgx/v4"
)

type StudentDB interface {
	CreateTable(ctx context.Context) error
	InsertStudent(ctx context.Context, student model.Student) error
	GetStudentByRollNo(ctx context.Context, rollNo int) (model.Student, error)
	GetAllStudents(ctx context.Context) ([]model.Student, error)
	TruncateTable(ctx context.Context) error 
}

type PostgresAdapter struct {
	DB *pgx.Conn
}

func NewPostgresAdapter(pool *pgx.Conn) *PostgresAdapter {
	return &PostgresAdapter{DB: pool}
}

func (a *PostgresAdapter) CreateTable(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS students (
			roll_no INT PRIMARY KEY,
			name TEXT NOT NULL,
			marks INT NOT NULL
	);`
	_, err := a.DB.Exec(ctx, query)
	return err
}

func (a *PostgresAdapter) InsertStudent(ctx context.Context, student model.Student) error {
	query := `INSERT INTO students (roll_no, name, marks) VALUES ($1, $2, $3)`
	_, err := a.DB.Exec(ctx, query, student.RollNo, student.Name, student.Marks)
	return err
}

func (a *PostgresAdapter) GetStudentByRollNo(ctx context.Context, rollNo int) (model.Student, error) {
	var student model.Student
	query := `SELECT roll_no, name, marks FROM students WHERE roll_no=$1`
	row := a.DB.QueryRow(ctx, query, rollNo)
	err := row.Scan(&student.RollNo, &student.Name, &student.Marks)
	return student, err
}

func (a *PostgresAdapter) GetAllStudents(ctx context.Context) ([]model.Student, error) {
	var students []model.Student
	query := `SELECT roll_no, name, marks FROM students`
	rows, err := a.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var student model.Student
		err := rows.Scan(&student.RollNo, &student.Name, &student.Marks)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

func (r *PostgresAdapter) TruncateTable(ctx context.Context) error {
	_, err := r.DB.Exec(ctx, "TRUNCATE TABLE students")
	return err
}
