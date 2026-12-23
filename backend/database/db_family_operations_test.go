package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFamilyRepository_CRUD(t *testing.T) {
	pool := SetupTestDb(t)
	ctx := context.Background()
	repo := FamilyRepository{pool}
	testUser, _, _, _, err := PrepareTestObjects(pool, 1)
	require.NoError(t, err)

	_, err = repo.GetByAdminID(ctx, testUser.ID)
	require.Error(t, err)

	family, err := repo.Create(ctx, Family{Name: "family", AdminID: testUser.ID})
	require.NoError(t, err)
	require.Equal(t, "family", family.Name)

	byAdmin, err := repo.GetByAdminID(ctx, testUser.ID)
	require.NoError(t, err)
	require.Equal(t, family, byAdmin)

	// Пользователь-администратор может владеть только одной семьёй.
	_, err = repo.Create(ctx, Family{Name: "second", AdminID: testUser.ID})
	require.Error(t, err)

	newName := "new_name"
	require.NoError(t, repo.Update(ctx, family.ID, FamilyParams{Name: &newName}))
	byAdmin, err = repo.GetByAdminID(ctx, testUser.ID)
	require.NoError(t, err)
	require.Equal(t, "new_name", byAdmin.Name)

	require.NoError(t, repo.Delete(ctx, family.ID))
	_, err = repo.GetByAdminID(ctx, testUser.ID)
	require.Error(t, err)
}
