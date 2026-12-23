package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserRepository_CreateAndGetByUsername(t *testing.T) {
	pool := SetupTestDb(t)
	repo := &UserRepository{pool}
	ctx := context.Background()

	created, err := repo.Create(ctx, User{Username: "secure", PasswordHash: "hashed-secret"})
	require.NoError(t, err)
	require.Equal(t, "secure", created.Username)
	require.Equal(t, "hashed-secret", created.PasswordHash)

	found, err := repo.GetByUsername(ctx, "secure")
	require.NoError(t, err)
	require.Equal(t, created, found)

	_, err = repo.GetByUsername(ctx, "missing")
	require.Error(t, err)
}
