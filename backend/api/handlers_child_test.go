package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"testing"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestChildrenListEndpoint(t *testing.T) {
	t.Run("filters are parsed", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.ChildParams) bool {
			return p.Name != nil && *p.Name == "Masha" &&
				p.UserID != nil && *p.UserID == 7 &&
				p.FamilyID != nil && *p.FamilyID == 3
		})).Return([]database.Child{{ID: 1, Name: "Masha", UserID: 7, FamilyID: 3}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/children?name=Masha&user_id=7&family_id=3", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, []database.Child{{ID: 1, Name: "Masha", UserID: 7, FamilyID: 3}}, decodeBody[[]database.Child](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid user_id", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodGet, "/api/v1/children?user_id=abc", "")

		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.True(t, strings.Contains(rec.Body.String(), "invalid user_id"))
		app.assertExpectations(t)
	})

	t.Run("invalid family_id", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodGet, "/api/v1/children?family_id=xyz", "")

		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.True(t, strings.Contains(rec.Body.String(), "invalid family_id"))
		app.assertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetManyByParams", mock.Anything, mock.Anything).Return(nil, errors.New("db is down")).Once()

		rec := app.request(http.MethodGet, "/api/v1/children", "")

		requireErrorBody(t, rec, http.StatusInternalServerError, "error getting children")
		app.assertExpectations(t)
	})
}

func TestChildGetEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 5).Return(database.Child{ID: 5, Name: "Masha", UserID: 1}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/children/5", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, database.Child{ID: 5, Name: "Masha", UserID: 1}, decodeBody[database.Child](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/children/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid child id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 404).Return(database.Child{}, sql.ErrNoRows).Once()
		rec := app.request(http.MethodGet, "/api/v1/children/404", "")
		requireErrorBody(t, rec, http.StatusNotFound, "child not found")
		app.assertExpectations(t)
	})
}

func TestChildCreateEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.children.On("Create", mock.Anything, mock.MatchedBy(func(c database.Child) bool {
			return c.Name == "Masha" && c.UserID == 1 && c.FamilyID == 2
		})).Return(database.Child{ID: 10, Name: "Masha", UserID: 1, FamilyID: 2}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":"Masha","user_id":1,"family_id":2}`)

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, database.Child{ID: 10, Name: "Masha", UserID: 1, FamilyID: 2}, decodeBody[database.Child](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("family_id foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.children.On("Create", mock.Anything, mock.Anything).Return(database.Child{}, &pgconn.PgError{
			Code:           "23503",
			ConstraintName: "children_family_id_key",
		}).Once()

		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":"Masha","user_id":1,"family_id":999}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "family_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("user_id foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.children.On("Create", mock.Anything, mock.Anything).Return(database.Child{}, &pgconn.PgError{
			Code:           "23503",
			ConstraintName: "children_user_id_fkey",
		}).Once()

		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":"Masha","user_id":999,"family_id":2}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "user_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("other repository error returns 500", func(t *testing.T) {
		app := newTestApp()
		app.children.On("Create", mock.Anything, mock.Anything).Return(database.Child{}, errors.New("insert failed")).Once()

		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":"Masha","user_id":1}`)

		requireErrorBody(t, rec, http.StatusInternalServerError, "error creating child")
		app.assertExpectations(t)
	})
}

func TestChildUpdateEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 5).Return(database.Child{ID: 5, Name: "Old", UserID: 1}, nil).Once()
		app.children.On("Update", mock.Anything, int64(5), mock.MatchedBy(func(p database.ChildParams) bool {
			return p.Name != nil && *p.Name == "New" &&
				p.UserID != nil && *p.UserID == 1 &&
				p.FamilyID != nil && *p.FamilyID == 2
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/children/5", `{"name":"New","user_id":1,"family_id":2}`)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("family_id foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 5).Return(database.Child{ID: 5}, nil).Once()
		app.children.On("Update", mock.Anything, int64(5), mock.Anything).Return(&pgconn.PgError{
			Code:           "23503",
			ConstraintName: "children_family_id_key",
		}).Once()

		rec := app.request(http.MethodPatch, "/api/v1/children/5", `{"family_id":999}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "family_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 404).Return(database.Child{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodPatch, "/api/v1/children/404", `{"name":"New"}`)

		requireErrorBody(t, rec, http.StatusNotFound, "no such child")
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPatch, "/api/v1/children/5", `nope`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})
}

func TestChildDeleteEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 5).Return(database.Child{ID: 5}, nil).Once()
		app.children.On("Delete", mock.Anything, int64(5)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/children/5", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodDelete, "/api/v1/children/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid child id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.children.On("GetById", mock.Anything, 404).Return(database.Child{}, sql.ErrNoRows).Once()
		rec := app.request(http.MethodDelete, "/api/v1/children/404", "")
		requireErrorBody(t, rec, http.StatusNotFound, "no such child")
		app.assertExpectations(t)
	})
}
