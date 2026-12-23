package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type FamilyRepository struct {
	Db *pgxpool.Pool
}
type FamilyParams struct {
	Name    *string `database:"name" json:"name"`
	AdminId *int64  `database:"admin_id" json:"admin_id"`
}

const familyColumns = "id, COALESCE(name, '') AS name, COALESCE(admin_id, 0) AS admin_id"

func (repo *FamilyRepository) GetById(ctx context.Context, id int) (Family, error) {
	var f Family
	err := repo.Db.QueryRow(ctx, "SELECT "+familyColumns+" FROM families WHERE id = $1", id).Scan(&f.ID, &f.Name, &f.AdminID)
	return f, err
}

func (repo *FamilyRepository) GetManyByParams(ctx context.Context, p FamilyParams) ([]Family, error) {
	sets, args := prepareFamilyParams(p)
	query := "SELECT " + familyColumns + " FROM families"
	if len(sets) > 0 {
		query += " WHERE " + strings.Join(sets, " AND ")
	}

	rows, err := repo.Db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	families := make([]Family, 0)
	for rows.Next() {
		var f Family
		if err := rows.Scan(&f.ID, &f.Name, &f.AdminID); err != nil {
			return nil, err
		}
		families = append(families, f)
	}
	return families, rows.Err()
}

func prepareFamilyParams(p FamilyParams) ([]string, []any) {
	var (
		sets []string
		args []any
	)

	add := func(col string, val any) {
		args = append(args, val)
		sets = append(sets, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	if p.Name != nil {
		add("name", *p.Name)
	}
	if p.AdminId != nil {
		add("admin_id", *p.AdminId)
	}
	return sets, args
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
	sets, args := prepareFamilyParams(p)

	if len(sets) == 0 {
		return nil
	}

	args = append(args, id)
	query := fmt.Sprintf(
		"UPDATE families SET %s WHERE id = $%d",
		strings.Join(sets, ", "),
		len(args),
	)

	tag, err := repo.Db.Exec(ctx, query, args...)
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
