package api

import (
	"FSchedule/database"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetFamilies(w http.ResponseWriter, r *http.Request) {
	var params database.FamilyParams
	q := r.URL.Query()

	if q.Has("name") {
		params.Name = new(q.Get("name"))
	}
	if q.Has("admin_id") {
		adminID, err := strconv.ParseInt(q.Get("admin_id"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid admin_id")
			return
		}
		params.AdminId = new(adminID)
	}

	families, err := h.store.Families.GetManyByParams(r.Context(), params)
	if err != nil {
		h.logger.Error("error getting families", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting families")
		return
	}
	writeJSON(w, http.StatusOK, families)
}

func (h *Handler) GetFamily(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid family id")
		return
	}
	family, err := h.store.Families.GetById(r.Context(), id)
	if err != nil {
		h.logger.Error("family not found", "err", err)
		writeError(w, http.StatusNotFound, "family not found")
		return
	}
	writeJSON(w, http.StatusOK, family)
}

func (h *Handler) CreateFamily(w http.ResponseWriter, r *http.Request) {
	var family database.Family
	if err := json.NewDecoder(r.Body).Decode(&family); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	family.Name = strings.TrimSpace(family.Name)
	if family.Name == "" || family.AdminID == 0 {
		writeError(w, http.StatusBadRequest, "name and admin_id are required")
		return
	}
	created, err := h.store.Families.Create(r.Context(), family)
	if err != nil {
		h.logger.Error("error creating family", "err", err)
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error creating family")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateFamily(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid family id")
		return
	}
	var params database.FamilyParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	family, err := h.store.Families.GetById(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such family")
		return
	}
	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			writeError(w, http.StatusBadRequest, "name cannot be empty")
			return
		}
		params.Name = &name
	}
	if params.AdminId != nil && *params.AdminId == 0 {
		writeError(w, http.StatusBadRequest, "admin_id is required")
		return
	}

	if err := h.store.Families.Update(r.Context(), family.ID, params); err != nil {
		h.logger.Error("error updating family", "err", err)
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error updating family")
		return
	}
	writeResponse(w, http.StatusOK)
}

func (h *Handler) DeleteFamily(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid family id")
		return
	}
	if _, err := h.store.Families.GetById(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "no such family")
		return
	}
	if err := h.store.Families.Delete(r.Context(), int64(id)); err != nil {
		writeError(w, http.StatusInternalServerError, "error deleting family")
		return
	}
	writeNoContent(w)
}
