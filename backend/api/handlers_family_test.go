package api

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestFamiliesEndpoints(t *testing.T) {
	own := database.Family{ID: 7, Name: "Ivanovy", AdminID: testUserID}

	t.Run("list returns own family", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/families", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, []database.Family{own}, decodeBody[[]database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("list without family returns empty array", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodGet, "/api/v1/families", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, decodeBody[[]database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("list store error", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, errors.New("db is down")).Once()

		rec := app.request(http.MethodGet, "/api/v1/families", "")

		requireErrorBody(t, rec, http.StatusInternalServerError, "error getting family")
		app.assertExpectations(t)
	})

	t.Run("get own family", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/families/7", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, own, decodeBody[database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("get other family is hidden", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/families/8", "")

		requireErrorBody(t, rec, http.StatusNotFound, "family not found")
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/families/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid family id")
		app.assertExpectations(t)
	})

	t.Run("create family for current user", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()
		app.families.On("Create", mock.Anything, mock.MatchedBy(func(f database.Family) bool {
			return f.Name == "Ivanovy" && f.AdminID == testUserID
		})).Return(own, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"  Ivanovy  ","admin_id":999}`)

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, own, decodeBody[database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("only one family allowed", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"Second"}`)

		requireErrorBody(t, rec, http.StatusConflict, "family already exists")
		app.assertExpectations(t)
	})

	t.Run("database unique violation becomes conflict", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()
		app.families.On("Create", mock.Anything, mock.Anything).Return(database.Family{}, &pgconn.PgError{Code: "23505"}).Once()

		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"Ivanovy"}`)

		requireErrorBody(t, rec, http.StatusConflict, "family already exists")
		app.assertExpectations(t)
	})

	t.Run("create requires name", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"   "}`)
		requireErrorBody(t, rec, http.StatusBadRequest, "name is required")
		app.assertExpectations(t)
	})

	t.Run("update own family", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()
		app.families.On("Update", mock.Anything, int64(7), mock.MatchedBy(func(p database.FamilyParams) bool {
			return p.Name != nil && *p.Name == "New"
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/7", `{"name":"  New  ","admin_id":42}`)

		require.Equal(t, http.StatusOK, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("update other family is hidden", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/8", `{"name":"New"}`)

		requireErrorBody(t, rec, http.StatusNotFound, "no such family")
		app.assertExpectations(t)
	})

	t.Run("update requires name", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/7", `{"name":" "}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "name is required")
		app.assertExpectations(t)
	})

	t.Run("delete own family", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()
		app.families.On("Delete", mock.Anything, int64(7)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/families/7", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("delete other family is hidden", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(own, nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/families/8", "")

		requireErrorBody(t, rec, http.StatusNotFound, "no such family")
		app.assertExpectations(t)
	})
}
