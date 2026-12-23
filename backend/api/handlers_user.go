package api

import (
	"FSchedule/database"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	var params database.UserParams
	q := r.URL.Query()
	if q.Has("username") {
		params.UserName = new(q.Get("username"))
	}

	users, err := h.store.Users.GetManyByParams(r.Context(), params)
	if err != nil {
		h.logger.Error("error getting users", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting users")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		h.logger.Error("no id given in Get User", "err", err)
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	u, err := h.store.Users.GetById(r.Context(), id)
	if err != nil {
		h.logger.Error("user not found", "err", err)
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.URL.Query().Get("username"))
	if username == "" {
		// Поддерживаем и JSON-тело {"username": "..."} (как описано в api.yml).
		var input database.User
		if err := json.NewDecoder(r.Body).Decode(&input); err == nil {
			username = strings.TrimSpace(input.Username)
		}
	}
	if username == "" {
		writeError(w, http.StatusBadRequest, "username is required")
		return
	}
	if _, err := h.store.Users.GetByUsername(r.Context(), username); err == nil {
		writeError(w, http.StatusConflict, "such user is already created")
		return
	}

	user, err := h.store.Users.Create(r.Context(), database.User{Username: username})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error creating user")
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	var params database.UserParams
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	var id int
	if _, err = fmt.Sscanf(idStr, "%d", &id); err != nil {
		h.logger.Error("no id given in Update User", "err", err)
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	u, err := h.store.Users.GetById(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such user")
		return
	}
	if params.UserName != nil {
		if existing, err0 := h.store.Users.GetByUsername(r.Context(), *params.UserName); err0 == nil && existing.ID != u.ID {
			writeError(w, http.StatusBadRequest, "user exists")
			return
		}
	}

	err = h.store.Users.Update(r.Context(), u.ID, params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error updating user")
		return
	}
	writeResponse(w, http.StatusOK)
}

func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	var id int
	if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		h.logger.Error("no id given in delete user", "err", err)
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if _, err := h.store.Users.GetById(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "no such user")
		return
	}
	err := h.store.Users.Delete(r.Context(), int64(id))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error deleting user")
		return
	}
	writeNoContent(w)
}
