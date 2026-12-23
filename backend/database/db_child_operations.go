package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChildRepository struct {
	Db *pgxpool.Pool
}
type ChildParams struct {
	Name     *string `database:"name" json:"name"`
	UserID   *int64  `database:"user_id" json:"user_id"`
	FamilyID *int64  `database:"family_id" json:"family_id"`
}

// family_id в БД может быть NULL (ребёнок ещё не добавлен в семью),
// поэтому читаем его через COALESCE, а 0 при записи превращаем в NULL.
const childColumns = "id, name, user_id, COALESCE(family_id, 0)"

func (repo *ChildRepository) GetById(ctx context.Context, id int) (Child, error) {
	var e Child
	err := repo.Db.QueryRow(ctx, "SELECT "+childColumns+" FROM children WHERE id = $1", id).Scan(&e.ID, &e.Name, &e.UserID, &e.FamilyID)
	return e, err
}
func (repo *ChildRepository) GetManyByParams(ctx context.Context, p ChildParams) ([]Child, error) {
	sets, args := prepareChildParams(p)
	var query string
	if len(sets) == 0 {
		query = "SELECT " + childColumns + " FROM children"
	} else {
		query = fmt.Sprintf(
			"SELECT %s FROM children WHERE %s",
			childColumns,
			strings.Join(sets, " AND "),
		)
	}

	rows, err := repo.Db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	children := make([]Child, 0)
	for rows.Next() {
		var c Child
		if err := rows.Scan(&c.ID, &c.Name, &c.UserID, &c.FamilyID); err != nil {
			return nil, err
		}
		children = append(children, c)
	}
	return children, rows.Err()
}

func prepareChildParams(p ChildParams) ([]string, []any) {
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
	if p.UserID != nil {
		add("user_id", *p.UserID)
	}
	if p.FamilyID != nil {
		add("family_id", *p.FamilyID)
	}
	return sets, args
}

func (repo *ChildRepository) Create(ctx context.Context, c Child) (Child, error) {
	_, err := repo.Db.Exec(ctx,
		"INSERT INTO children (name, user_id, family_id) VALUES ($1, $2, NULLIF($3::bigint, 0))",
		c.Name, c.UserID, c.FamilyID,
	)
	if err != nil {
		return Child{}, err
	}
	child := Child{}
	err = repo.Db.QueryRow(ctx, "SELECT "+childColumns+" FROM children WHERE name = $1 AND user_id = $2 ORDER BY id DESC LIMIT 1", c.Name, c.UserID).Scan(&child.ID, &child.Name, &child.UserID, &child.FamilyID)
	if err != nil {
		return Child{}, err
	}
	return child, nil
}

func (repo *ChildRepository) Update(ctx context.Context, id int64, p ChildParams) error {
	sets, args := prepareChildParams(p)

	if len(sets) == 0 {
		return nil
	}

	args = append(args, id)
	query := fmt.Sprintf(
		"UPDATE children SET %s WHERE id = $%d",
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

func (repo *ChildRepository) Delete(ctx context.Context, id int64) error {
	_, err := repo.Db.Exec(ctx, "DELETE FROM children WHERE id = $1", id)
	return err
}
