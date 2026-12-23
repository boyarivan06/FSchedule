package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"FSchedule/database"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) parseEventFilters(r *http.Request) (database.EventParams, bool) {
	var params database.EventParams
	q := r.URL.Query()

	if q.Has("name") {
		params.Name = new(q.Get("name"))
	}
	if q.Has("start_at") {
		t, err := time.Parse(time.RFC3339, q.Get("start_at"))
		if err != nil {
			return params, false
		}
		params.StartAt = new(t)
	}
	if q.Has("end_at") {
		t, err := time.Parse(time.RFC3339, q.Get("end_at"))
		if err != nil {
			return params, false
		}
		params.EndAt = new(t)
	}
	if q.Has("repeat") {
		v, err := strconv.ParseInt(q.Get("repeat"), 10, 64)
		if err != nil {
			return params, false
		}
		params.Repeat = new(v)
	}
	if q.Has("child_id") {
		v, err := strconv.ParseInt(q.Get("child_id"), 10, 64)
		if err != nil {
			return params, false
		}
		params.ChildID = new(v)
	}
	return params, true
}

func (h *Handler) GetEvents(w http.ResponseWriter, r *http.Request) {
	params, ok := h.parseEventFilters(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid query parameter")
		return
	}
	allowed, err := h.allowedChildIDs(r)
	if err != nil {
		h.logger.Error("error getting family children", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting events")
		return
	}
	if len(allowed) == 0 {
		writeJSON(w, http.StatusOK, []database.Event{})
		return
	}
	if params.ChildID != nil && !allowed[*params.ChildID] {
		writeJSON(w, http.StatusOK, []database.Event{})
		return
	}

	events, err := h.store.Events.GetManyByParams(r.Context(), params)
	if err != nil {
		h.logger.Error("error getting events", "err", err)
		writeError(w, http.StatusInternalServerError, "error getting events")
		return
	}
	filtered := make([]database.Event, 0, len(events))
	for _, event := range events {
		if allowed[event.ChildID] {
			filtered = append(filtered, event)
		}
	}
	writeJSON(w, http.StatusOK, filtered)
}

func (h *Handler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}
	allowed, err := h.allowedChildIDs(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family children")
		return
	}
	event, err := h.store.Events.GetById(r.Context(), id)
	if err != nil || !allowed[event.ChildID] {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var input database.Event
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	allowed, err := h.allowedChildIDs(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family children")
		return
	}
	if !allowed[input.ChildID] {
		writeError(w, http.StatusBadRequest, "child_id does not belong to your family")
		return
	}
	event, err := h.store.Events.Create(r.Context(), input)
	if err != nil {
		h.logger.Error("error creating event", "err", err)
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error creating event")
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

func (h *Handler) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}
	allowed, err := h.allowedChildIDs(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family children")
		return
	}
	event, err := h.store.Events.GetById(r.Context(), id)
	if err != nil || !allowed[event.ChildID] {
		writeError(w, http.StatusNotFound, "no such event")
		return
	}
	var params database.EventParams
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if params.ChildID != nil && !allowed[*params.ChildID] {
		writeError(w, http.StatusBadRequest, "child_id does not belong to your family")
		return
	}
	if err := h.store.Events.Update(r.Context(), event.ID, params); err != nil {
		h.logger.Error("error updating event", "err", err)
		if writeForeignKeyError(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, "error updating event")
		return
	}
	writeResponse(w, http.StatusOK)
}

func (h *Handler) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid event id")
		return
	}
	allowed, err := h.allowedChildIDs(r)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "error getting family children")
		return
	}
	event, err := h.store.Events.GetById(r.Context(), id)
	if err != nil || !allowed[event.ChildID] {
		writeError(w, http.StatusNotFound, "no such event")
		return
	}
	if err := h.store.Events.Delete(r.Context(), event.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "error deleting event")
		return
	}
	writeNoContent(w)
}
