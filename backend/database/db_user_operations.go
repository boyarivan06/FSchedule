package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	Db *pgxpool.Pool
}

const userColumns = "id, username, COALESCE(password_hash, '')"

func (repo *UserRepository) GetByUsername(ctx context.Context, username string) (User, error) {
	var user User
	err := repo.Db.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE username = $1", username).Scan(&user.ID, &user.Username, &user.PasswordHash)
	return user, err
}

func (repo *UserRepository) Create(ctx context.Context, u User) (User, error) {
	var user User
	err := repo.Db.QueryRow(ctx,
		"INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING "+userColumns,
		u.Username, u.PasswordHash,
	).Scan(&user.ID, &user.Username, &user.PasswordHash)
	if err != nil {
		return User{}, err
	}
	return user, nil
}
