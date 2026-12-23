package api

import (
	"database/sql"
	"net/http"
	"testing"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/stretchr/testify/require"
)

func allowEventFamily(app *testApp, children []database.Child) {
	app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
	app.children.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.ChildParams) bool {
		return p.FamilyID != nil && *p.FamilyID == testFamily.ID
	})).Return(children, nil).Once()
}

func TestEventsEndpoints(t *testing.T) {
	t.Run("list filters out events of another family", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.EventParams) bool {
			return p.ChildID == nil && p.Name == nil && p.Repeat == nil && p.StartAt == nil && p.EndAt == nil
		})).Return([]database.Event{
			{ID: 1, Name: "own", ChildID: 2},
			{ID: 2, Name: "foreign", ChildID: 99},
		}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/events", "")

		require.Equal(t, http.StatusOK, rec.Code)
		events := decodeBody[[]database.Event](t, rec)
		require.Len(t, events, 1)
		require.Equal(t, int64(1), events[0].ID)
		app.assertExpectations(t)
	})

	t.Run("list passes filters and hides foreign child_id", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.EventParams) bool {
			return p.Name != nil && *p.Name == "Birthday" &&
				p.Repeat != nil && *p.Repeat == 3 &&
				p.ChildID != nil && *p.ChildID == 2
		})).Return([]database.Event{{ID: 3, Name: "Birthday", ChildID: 2}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/events?name=Birthday&repeat=3&child_id=2", "")
		require.Equal(t, http.StatusOK, rec.Code)

		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		rec = app.request(http.MethodGet, "/api/v1/events?child_id=99", "")
		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, decodeBody[[]database.Event](t, rec))
		app.assertExpectations(t)
	})

	t.Run("list without family returns empty array", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodGet, "/api/v1/events", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, decodeBody[[]database.Event](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid query returns 400", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/events?start_at=nope", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid query parameter")
		app.assertExpectations(t)
	})

	t.Run("get own event", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, Name: "Sport", ChildID: 2}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/events/1", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "Sport", decodeBody[database.Event](t, rec).Name)
		app.assertExpectations(t)
	})

	t.Run("get event of another family is hidden", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, ChildID: 99}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/events/1", "")

		requireErrorBody(t, rec, http.StatusNotFound, "event not found")
		app.assertExpectations(t)
	})

	t.Run("create event for own child", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("Create", mock.Anything, mock.MatchedBy(func(e database.Event) bool {
			return e.Name == "Sport" && e.ChildID == 2
		})).Return(database.Event{ID: 5, Name: "Sport", ChildID: 2}, nil).Once()

		body := `{"name":"Sport","child_id":2,"start_at":"2026-12-23T18:00:00Z","end_at":"2026-12-23T19:00:00Z","repeat":3}`
		rec := app.request(http.MethodPost, "/api/v1/events", body)

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, int64(5), decodeBody[database.Event](t, rec).ID)
		app.assertExpectations(t)
	})

	t.Run("create event for another family child is rejected", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})

		body := `{"name":"Sport","child_id":99,"start_at":"2026-12-23T18:00:00Z","end_at":"2026-12-23T19:00:00Z","repeat":0}`
		rec := app.request(http.MethodPost, "/api/v1/events", body)

		requireErrorBody(t, rec, http.StatusBadRequest, "child_id does not belong to your family")
		app.assertExpectations(t)
	})

	t.Run("update own event", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, ChildID: 2}, nil).Once()
		app.events.On("Update", mock.Anything, int64(1), mock.MatchedBy(func(p database.EventParams) bool {
			return p.Name != nil && *p.Name == "New"
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/events/1", `{"name":"New"}`)

		require.Equal(t, http.StatusOK, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("update cannot move event to another family", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, ChildID: 2}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/events/1", `{"child_id":99}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "child_id does not belong to your family")
		app.assertExpectations(t)
	})

	t.Run("update event of another family is hidden", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, ChildID: 99}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/events/1", `{"name":"New"}`)

		requireErrorBody(t, rec, http.StatusNotFound, "no such event")
		app.assertExpectations(t)
	})

	t.Run("delete own event", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, ChildID: 2}, nil).Once()
		app.events.On("Delete", mock.Anything, int64(1)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/events/1", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("delete event of another family is hidden", func(t *testing.T) {
		app := newTestApp()
		allowEventFamily(app, []database.Child{{ID: 2, FamilyID: 7}})
		app.events.On("GetById", mock.Anything, 1).Return(database.Event{ID: 1, ChildID: 99}, nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/events/1", "")

		requireErrorBody(t, rec, http.StatusNotFound, "no such event")
		app.assertExpectations(t)
	})
}
