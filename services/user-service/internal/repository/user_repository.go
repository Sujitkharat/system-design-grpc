package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        string
	Name      string
	Email     string
	CreatedAt time.Time
}

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) Create(name, email string) (string, error) {
	id := uuid.New().String()

	_, err := r.DB.Exec(
		`INSERT INTO users (id, name, email) VALUES ($1, $2, $3)`,
		id, name, email,
	)

	return id, err
}

func (r *UserRepository) Get(id string) (*User, error) {
	row := r.DB.QueryRow(
		`SELECT id, name, email, created_at FROM users WHERE id=$1`, id,
	)

	user := &User{}
	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) Exists(id string) (bool, error) {
	row := r.DB.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)`, id,
	)

	var exists bool
	err := row.Scan(&exists)
	return exists, err
}
