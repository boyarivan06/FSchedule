package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"FSchedule/database"
)

func (h *Handler) familyForUser(ctx context.Context, userID int64) (database.Family, error) {
	return h.store.Families.GetByAdminID(ctx, userID)
}

func (h *Handler) allowedChildIDs(r *http.Request) (map[int64]bool, error) {
	children, err := h.childrenForUser(r.Context(), currentUserID(r))
	if err != nil {
		return nil, err
	}
	allowed := make(map[int64]bool, len(children))
	for _, child := range children {
		allowed[child.ID] = true
	}
	return allowed, nil
}

func (h *Handler) childrenForUser(ctx context.Context, userID int64) ([]database.Child, error) {
	family, err := h.familyForUser(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return []database.Child{}, nil
	}
	if err != nil {
		return nil, err
	}
	return h.store.Children.GetManyByParams(ctx, database.ChildParams{FamilyID: &family.ID})
}
