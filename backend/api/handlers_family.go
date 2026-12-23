package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"FSchedule/database"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetFamilies(w http.ResponseWriter, r *http.Request) {
	family, err := h.store.Families.GetByAdminID(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, []database.Family{})
		return
	}
	if err != nil {
		h.logger.Error("error getting family", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
	writeJSON(w, http.StatusOK, []database.Family{family})
}

func (h *Handler) GetFamily(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid family id")
		return
	}
	family, err := h.store.Families.GetByAdminID(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && family.ID != id) {
		writeError(w, http.StatusNotFound, "family not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
	writeJSON(w, http.StatusOK, family)
}

func (h *Handler) CreateFamily(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	uid := currentUserID(r)
	if _, err := h.store.Families.GetByAdminID(r.Context(), uid); err == nil {
		writeError(w, http.StatusConflict, "family already exists")
		return
	} else if !errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusInternalServerError, "error checking family")
		return
	}

	created, err := h.store.Families.Create(r.Context(), database.Family{Name: name, AdminID: uid})
	if err != nil {
		h.logger.Error("error creating family", "err", err)
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "family already exists")
			return
		}
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error creating family")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateFamily(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid family id")
		return
	}
	family, err := h.store.Families.GetByAdminID(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && family.ID != id) {
		writeError(w, http.StatusNotFound, "no such family")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}

	var input struct {
		Name *string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if input.Name == nil || strings.TrimSpace(*input.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	name := strings.TrimSpace(*input.Name)
	if err := h.store.Families.Update(r.Context(), family.ID, database.FamilyParams{Name: &name}); err != nil {
		h.logger.Error("error updating family", "err", err)
		writeError(w, http.StatusInternalServerError, "error updating family")
		return
	}
	writeResponse(w, http.StatusOK)
}

func (h *Handler) DeleteFamily(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid family id")
		return
	}
	family, err := h.store.Families.GetByAdminID(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) || (err == nil && family.ID != id) {
		writeError(w, http.StatusNotFound, "no such family")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
	if err := h.store.Families.Delete(r.Context(), family.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "error deleting family")
		return
	}
	writeNoContent(w)
}
