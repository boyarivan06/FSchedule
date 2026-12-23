package api

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// writeForeignKeyError превращает нарушение внешнего ключа PostgreSQL (SQLSTATE 23503)
// в понятный ответ 400 вместо 500 и возвращает true, если ошибка была обработана.
func writeForeignKeyError(w http.ResponseWriter, err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		return false
	}

	field := "related record"
	switch pgErr.ConstraintName {
	case "children_user_id_fkey":
		field = "user_id"
	case "children_family_id_key":
		field = "family_id"
	case "events_child_id_fkey":
		field = "child_id"
	case "families_admin_id_key":
		field = "admin_id"
	}

	writeError(w, http.StatusBadRequest, field+" does not exist")
	return true
}
