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

func (h *Handler) GetChildren(w http.ResponseWriter, r *http.Request) {
	family, err := h.familyForUser(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusOK, []database.Child{})
		return
	}
	if err != nil {
		h.logger.Error("error getting family", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting children")
		return
	}
	params := database.ChildParams{FamilyID: &family.ID}
	if name := r.URL.Query().Get("name"); name != "" {
		params.Name = &name
	}
	children, err := h.store.Children.GetManyByParams(r.Context(), params)
	if err != nil {
		h.logger.Error("error getting children", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting children")
		return
	}
	writeJSON(w, http.StatusOK, children)
}

func (h *Handler) GetChild(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid child id")
		return
	}
	family, err := h.familyForUser(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "child not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
	child, err := h.store.Children.GetById(r.Context(), id)
	if err != nil || child.FamilyID != family.ID {
		writeError(w, http.StatusNotFound, "child not found")
		return
	}
	writeJSON(w, http.StatusOK, child)
}

func (h *Handler) CreateChild(w http.ResponseWriter, r *http.Request) {
	family, err := h.familyForUser(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusBadRequest, "create a family first")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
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
	child, err := h.store.Children.Create(r.Context(), database.Child{
		Name:     name,
		UserID:   currentUserID(r),
		FamilyID: family.ID,
	})
	if err != nil {
		h.logger.Error("error creating child", "err", err)
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error creating child")
		return
	}
	writeJSON(w, http.StatusCreated, child)
}

func (h *Handler) UpdateChild(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid child id")
		return
	}
	family, err := h.familyForUser(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "no such child")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
	child, err := h.store.Children.GetById(r.Context(), id)
	if err != nil || child.FamilyID != family.ID {
		writeError(w, http.StatusNotFound, "no such child")
		return
	}
	var params database.ChildParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "name is required")
			return
		}
		params.Name = &name
	}
	params.UserID = nil
	params.FamilyID = nil
	if err := h.store.Children.Update(r.Context(), child.ID, params); err != nil {
		h.logger.Error("error updating child", "err", err)
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error updating child")
		return
	}
	writeResponse(w, http.StatusOK)
}

func (h *Handler) DeleteChild(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid child id")
		return
	}
	family, err := h.familyForUser(r.Context(), currentUserID(r))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "no such child")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family")
		return
	}
	child, err := h.store.Children.GetById(r.Context(), id)
	if err != nil || child.FamilyID != family.ID {
		writeError(w, http.StatusNotFound, "no such child")
		return
	}
	if err := h.store.Children.Delete(r.Context(), child.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "error deleting child")
		return
	}
	writeNoContent(w)
}
