//  user_repo.go (Outbound Postgres Adapter)

package postgres

import (
	"database/sql"
	"hex-user-app/internal/domain/entity"
)

type PostgresRepo struct {
	DB *sql.DB
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{DB: db}
}

func (p *PostgresRepo) Save(user *entity.User) error {
	_, err := p.DB.Exec("INSERT INTO users (name, email) VALUES ($1, $2)", user.Name, user.Email)
	return err
}
