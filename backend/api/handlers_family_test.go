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

func TestFamiliesListEndpoint(t *testing.T) {
	t.Run("filters are parsed", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.FamilyParams) bool {
			return p.Name != nil && *p.Name == "Ivanovy" &&
				p.AdminId != nil && *p.AdminId == 3
		})).Return([]database.Family{{ID: 1, Name: "Ivanovy", AdminID: 3}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/families?name=Ivanovy&admin_id=3", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, []database.Family{{ID: 1, Name: "Ivanovy", AdminID: 3}}, decodeBody[[]database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("without filters returns all families", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.FamilyParams) bool {
			return p.Name == nil && p.AdminId == nil
		})).Return([]database.Family{{ID: 1, Name: "Ivanovy", AdminID: 3}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/families", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Len(t, decodeBody[[]database.Family](t, rec), 1)
		app.assertExpectations(t)
	})

	t.Run("invalid admin_id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/families?admin_id=abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid admin_id")
		app.assertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetManyByParams", mock.Anything, mock.Anything).Return(nil, errors.New("db is down")).Once()

		rec := app.request(http.MethodGet, "/api/v1/families", "")

		requireErrorBody(t, rec, http.StatusInternalServerError, "error getting families")
		app.assertExpectations(t)
	})
}

func TestFamilyGetEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 1).Return(database.Family{ID: 1, Name: "Ivanovy", AdminID: 3}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/families/1", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, database.Family{ID: 1, Name: "Ivanovy", AdminID: 3}, decodeBody[database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/families/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid family id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 404).Return(database.Family{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodGet, "/api/v1/families/404", "")

		requireErrorBody(t, rec, http.StatusNotFound, "family not found")
		app.assertExpectations(t)
	})
}

func TestFamilyCreateEndpoint(t *testing.T) {
	t.Run("success trims name", func(t *testing.T) {
		app := newTestApp()
		app.families.On("Create", mock.Anything, mock.MatchedBy(func(f database.Family) bool {
			return f.Name == "Ivanovy" && f.AdminID == 3
		})).Return(database.Family{ID: 1, Name: "Ivanovy", AdminID: 3}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"  Ivanovy  ","admin_id":3}`)

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, database.Family{ID: 1, Name: "Ivanovy", AdminID: 3}, decodeBody[database.Family](t, rec))
		app.assertExpectations(t)
	})

	t.Run("name and admin_id are required", func(t *testing.T) {
		cases := []struct{ name, body string }{
			{name: "missing admin_id", body: `{"name":"Ivanovy"}`},
			{name: "blank name", body: `{"name":"   ","admin_id":3}`},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				app := newTestApp()
				rec := app.request(http.MethodPost, "/api/v1/families", tc.body)
				requireErrorBody(t, rec, http.StatusBadRequest, "name and admin_id are required")
				app.assertExpectations(t)
			})
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("admin_id foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.families.On("Create", mock.Anything, mock.Anything).Return(database.Family{}, &pgconn.PgError{
			Code:           "23503",
			ConstraintName: "families_admin_id_key",
		}).Once()

		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"Ivanovy","admin_id":999}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "admin_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("other repository error returns 500", func(t *testing.T) {
		app := newTestApp()
		app.families.On("Create", mock.Anything, mock.Anything).Return(database.Family{}, errors.New("insert failed")).Once()

		rec := app.request(http.MethodPost, "/api/v1/families", `{"name":"Ivanovy","admin_id":3}`)

		requireErrorBody(t, rec, http.StatusInternalServerError, "error creating family")
		app.assertExpectations(t)
	})
}

func TestFamilyUpdateEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 1).Return(database.Family{ID: 1, Name: "Old", AdminID: 3}, nil).Once()
		app.families.On("Update", mock.Anything, int64(1), mock.MatchedBy(func(p database.FamilyParams) bool {
			return p.Name != nil && *p.Name == "New" &&
				p.AdminId != nil && *p.AdminId == 4
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/1", `{"name":"  New  ","admin_id":4}`)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("blank name is rejected", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 1).Return(database.Family{ID: 1, Name: "Old", AdminID: 3}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/1", `{"name":"   "}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "name cannot be empty")
		app.assertExpectations(t)
	})

	t.Run("zero admin_id is rejected", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 1).Return(database.Family{ID: 1, Name: "Old", AdminID: 3}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/1", `{"admin_id":0}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "admin_id is required")
		app.assertExpectations(t)
	})

	t.Run("admin foreign key violation maps to 400", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 1).Return(database.Family{ID: 1, Name: "Old", AdminID: 3}, nil).Once()
		app.families.On("Update", mock.Anything, int64(1), mock.Anything).Return(&pgconn.PgError{
			Code:           "23503",
			ConstraintName: "families_admin_id_key",
		}).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/1", `{"admin_id":999}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "admin_id does not exist")
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPatch, "/api/v1/families/1", `nope`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 404).Return(database.Family{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodPatch, "/api/v1/families/404", `{"name":"New"}`)

		requireErrorBody(t, rec, http.StatusNotFound, "no such family")
		app.assertExpectations(t)
	})
}

func TestFamilyDeleteEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 1).Return(database.Family{ID: 1}, nil).Once()
		app.families.On("Delete", mock.Anything, int64(1)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/families/1", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodDelete, "/api/v1/families/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid family id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetById", mock.Anything, 404).Return(database.Family{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodDelete, "/api/v1/families/404", "")

		requireErrorBody(t, rec, http.StatusNotFound, "no such family")
		app.assertExpectations(t)
	})
}
