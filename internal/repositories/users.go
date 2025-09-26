package repositories

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
)

var (
	queries embed.FS
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) CreateUser(ctx context.Context, email, password string) (int64, error) {
	createUserBytes, err := queries.ReadFile("./queries/user/user_create.sql")
	if err != nil {
		return 0, fmt.Errorf("error to read query file")
	}

	var id int64

	err = u.db.QueryRowContext(
		ctx,
		string(createUserBytes),
		email,
		password,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error to create user")
	}

	return id, nil
}
