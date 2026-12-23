package database

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FamilyRepository struct {
	Db *pgxpool.Pool
}
type FamilyParams struct {
	Name *string `json:"name"`
}

const familyColumns = "id, COALESCE(name, '') AS name, COALESCE(admin_id, 0) AS admin_id"

func (repo *FamilyRepository) GetByAdminID(ctx context.Context, adminID int64) (Family, error) {
	var f Family
	err := repo.Db.QueryRow(ctx, "SELECT "+familyColumns+" FROM families WHERE admin_id = $1", adminID).Scan(&f.ID, &f.Name, &f.AdminID)
	return f, err
}

func (repo *FamilyRepository) Create(ctx context.Context, f Family) (Family, error) {
	var family Family
	err := repo.Db.QueryRow(ctx,
		"INSERT INTO families (name, admin_id) VALUES ($1, $2) RETURNING id, COALESCE(name, ''), COALESCE(admin_id, 0)",
		f.Name, f.AdminID,
	).Scan(&family.ID, &family.Name, &family.AdminID)
	if err != nil {
		return Family{}, err
	}
	return family, nil
}

func (repo *FamilyRepository) Update(ctx context.Context, id int64, p FamilyParams) error {
	if p.Name == nil {
		return nil
	}
	tag, err := repo.Db.Exec(ctx, "UPDATE families SET name = $1 WHERE id = $2", *p.Name, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (repo *FamilyRepository) Delete(ctx context.Context, id int64) error {
	_, err := repo.Db.Exec(ctx, "DELETE FROM families WHERE id = $1", id)
	return err
}
