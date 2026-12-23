package api

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	require.NoError(t, err)
	return parsed
}

func TestEventsListEndpoint(t *testing.T) {
	start := mustTime(t, "2026-12-23T18:00:00+03:00")
	end := mustTime(t, "2026-12-23T19:00:00+03:00")

	t.Run("all filters are parsed", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.EventParams) bool {
			return p.Name != nil && *p.Name == "Birthday" &&
				p.ChildID != nil && *p.ChildID == 5 &&
				p.Repeat != nil && *p.Repeat == 3 &&
				p.StartAt != nil && p.StartAt.Equal(start) &&
				p.EndAt != nil && p.EndAt.Equal(end)
		})).Return([]database.Event{{
			ID: 100, Name: "Birthday", StartAt: start, EndAt: end, Repeat: 3, ChildID: 5,
		}}, nil).Once()

		q := url.Values{}
		q.Set("name", "Birthday")
		q.Set("child_id", "5")
		q.Set("repeat", "3")
		q.Set("start_at", "2026-12-23T18:00:00+03:00")
		q.Set("end_at", "2026-12-23T19:00:00+03:00")

		rec := app.request(http.MethodGet, "/api/v1/events?"+q.Encode(), "")

		require.Equal(t, http.StatusOK, rec.Code)
		events := decodeBody[[]database.Event](t, rec)
		require.Len(t, events, 1)
		require.Equal(t, "Birthday", events[0].Name)
		require.True(t, events[0].StartAt.Equal(start))
		app.assertExpectations(t)
	})

	t.Run("without filters passes empty params", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.EventParams) bool {
			return p.Name == nil && p.StartAt == nil && p.EndAt == nil && p.Repeat == nil && p.ChildID == nil
		})).Return([]database.Event{}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/events", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, decodeBody[[]database.Event](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid query values", func(t *testing.T) {
		cases := []struct {
			name   string
			query  string
			substr string
		}{
			{name: "start_at", query: "start_at=not-a-date", substr: "invalid start_at"},
			{name: "end_at", query: "end_at=not-a-date", substr: "invalid end_at"},
			{name: "repeat", query: "repeat=abc", substr: "invalid repeat"},
			{name: "child_id", query: "child_id=abc", substr: "invalid child_id"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				app := newTestApp()
				rec := app.request(http.MethodGet, "/api/v1/events?"+tc.query, "")
				require.Equal(t, http.StatusBadRequest, rec.Code)
				require.Contains(t, rec.Body.String(), tc.substr)
				app.assertExpectations(t)
			})
		}
	})

	t.Run("repository error", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetManyByParams", mock.Anything, mock.Anything).Return(nil, errors.New("db is down")).Once()

		rec := app.request(http.MethodGet, "/api/v1/events", "")

		requireErrorBody(t, rec, http.StatusInternalServerError, "error getting events")
		app.assertExpectations(t)
	})
}

func TestEventGetEndpoint(t *testing.T) {
	start := mustTime(t, "2026-12-23T18:00:00+03:00")
	end := mustTime(t, "2026-12-23T19:00:00+03:00")
	event := database.Event{ID: 100, Name: "Birthday", StartAt: start, EndAt: end, Repeat: 1, ChildID: 5}

	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 100).Return(event, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/events/100", "")

		require.Equal(t, http.StatusOK, rec.Code)
		got := decodeBody[database.Event](t, rec)
		require.Equal(t, 100, int(got.ID))
		require.Equal(t, "Birthday", got.Name)
		require.True(t, got.StartAt.Equal(start))
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/events/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid event id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 404).Return(database.Event{}, sql.ErrNoRows).Once()
		rec := app.request(http.MethodGet, "/api/v1/events/404", "")
		requireErrorBody(t, rec, http.StatusNotFound, "event not found")
		app.assertExpectations(t)
	})
}

func TestEventCreateEndpoint(t *testing.T) {
	start := mustTime(t, "2026-12-23T18:00:00+03:00")
	end := mustTime(t, "2026-12-23T19:00:00+03:00")
	body := `{"name":"Birthday","start_at":"2026-12-23T18:00:00+03:00","end_at":"2026-12-23T19:00:00+03:00","repeat":1,"child_id":5}`

	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.events.On("Create", mock.Anything, mock.MatchedBy(func(e database.Event) bool {
			return e.Name == "Birthday" && e.Repeat == 1 && e.ChildID == 5 &&
				e.StartAt.Equal(start) && e.EndAt.Equal(end)
		})).Return(database.Event{ID: 100, Name: "Birthday", StartAt: start, EndAt: end, Repeat: 1, ChildID: 5}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/events", body)

		require.Equal(t, http.StatusCreated, rec.Code)
		created := decodeBody[database.Event](t, rec)
		require.Equal(t, 100, int(created.ID))
		require.Equal(t, 5, int(created.ChildID))
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/events", `{"name":`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("child_id foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.events.On("Create", mock.Anything, mock.Anything).Return(database.Event{}, &pgconn.PgError{
			Code:           "23503",
			ConstraintName: "events_child_id_fkey",
		}).Once()

		rec := app.request(http.MethodPost, "/api/v1/events", body)

		requireErrorBody(t, rec, http.StatusBadRequest, "child_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("other repository error returns 500", func(t *testing.T) {
		app := newTestApp()
		app.events.On("Create", mock.Anything, mock.Anything).Return(database.Event{}, errors.New("insert failed")).Once()

		rec := app.request(http.MethodPost, "/api/v1/events", body)

		requireErrorBody(t, rec, http.StatusInternalServerError, "error creating event")
		app.assertExpectations(t)
	})
}

func TestEventUpdateEndpoint(t *testing.T) {
	start := mustTime(t, "2026-12-23T18:00:00+03:00")
	end := mustTime(t, "2026-12-23T19:00:00+03:00")
	body := `{"name":"Birthday","start_at":"2026-12-23T18:00:00+03:00","end_at":"2026-12-23T19:00:00+03:00","repeat":3,"child_id":5}`

	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 100).Return(database.Event{ID: 100, Name: "Old"}, nil).Once()
		app.events.On("Update", mock.Anything, int64(100), mock.MatchedBy(func(p database.EventParams) bool {
			return p.Name != nil && *p.Name == "Birthday" &&
				p.ChildID != nil && *p.ChildID == 5 &&
				p.Repeat != nil && *p.Repeat == 3 &&
				p.StartAt != nil && p.StartAt.Equal(start) &&
				p.EndAt != nil && p.EndAt.Equal(end)
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/events/100", body)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("child_id foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 100).Return(database.Event{ID: 100}, nil).Once()
		app.events.On("Update", mock.Anything, int64(100), mock.Anything).Return(&pgconn.PgError{
			Code:           "23503",
			ConstraintName: "events_child_id_fkey",
		}).Once()

		rec := app.request(http.MethodPatch, "/api/v1/events/100", body)

		requireErrorBody(t, rec, http.StatusBadRequest, "child_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPatch, "/api/v1/events/100", `nope`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 404).Return(database.Event{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodPatch, "/api/v1/events/404", body)

		requireErrorBody(t, rec, http.StatusNotFound, "no such event")
		app.assertExpectations(t)
	})
}

func TestEventDeleteEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 100).Return(database.Event{ID: 100}, nil).Once()
		app.events.On("Delete", mock.Anything, int64(100)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/events/100", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodDelete, "/api/v1/events/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid event id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.events.On("GetById", mock.Anything, 404).Return(database.Event{}, sql.ErrNoRows).Once()
		rec := app.request(http.MethodDelete, "/api/v1/events/404", "")
		requireErrorBody(t, rec, http.StatusNotFound, "no such event")
		app.assertExpectations(t)
	})
}
