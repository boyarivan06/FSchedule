package api

import (
	"database/sql"
	"net/http"
	"testing"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/stretchr/testify/require"
)

var testFamily = database.Family{ID: 7, Name: "Ivanovy", AdminID: testUserID}

func TestChildrenEndpoints(t *testing.T) {
	t.Run("list returns children of own family", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.ChildParams) bool {
			return p.FamilyID != nil && *p.FamilyID == testFamily.ID && p.Name == nil
		})).Return([]database.Child{{ID: 2, Name: "Masha", UserID: 1, FamilyID: 7}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/children", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, []database.Child{{ID: 2, Name: "Masha", UserID: 1, FamilyID: 7}}, decodeBody[[]database.Child](t, rec))
		app.assertExpectations(t)
	})

	t.Run("list supports name filter and no family gives empty list", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.ChildParams) bool {
			return p.FamilyID != nil && *p.FamilyID == 7 && p.Name != nil && *p.Name == "Masha"
		})).Return([]database.Child{}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/children?name=Masha", "")

		require.Equal(t, http.StatusOK, rec.Code)
		app.assertExpectations(t)

		app2 := newTestApp()
		app2.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()
		rec = app2.request(http.MethodGet, "/api/v1/children", "")
		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, decodeBody[[]database.Child](t, rec))
		app2.assertExpectations(t)
	})

	t.Run("get own child", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, Name: "Masha", FamilyID: 7}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/children/2", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "Masha", decodeBody[database.Child](t, rec).Name)
		app.assertExpectations(t)
	})

	t.Run("child of another family is hidden", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, FamilyID: 99}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/children/2", "")

		requireErrorBody(t, rec, http.StatusNotFound, "child not found")
		app.assertExpectations(t)
	})

	t.Run("get child invalid id", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodGet, "/api/v1/children/abc", "")
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid child id")
		app.assertExpectations(t)
	})

	t.Run("create child in own family ignores family_id from body", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("Create", mock.Anything, mock.MatchedBy(func(c database.Child) bool {
			return c.Name == "Masha" && c.UserID == testUserID && c.FamilyID == testFamily.ID
		})).Return(database.Child{ID: 10, Name: "Masha", UserID: testUserID, FamilyID: 7}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":"  Masha  ","family_id":99,"user_id":99}`)

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, database.Child{ID: 10, Name: "Masha", UserID: testUserID, FamilyID: 7}, decodeBody[database.Child](t, rec))
		app.assertExpectations(t)
	})

	t.Run("create child requires family and name", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()
		rec := app.request(http.MethodPost, "/api/v1/children", `{"name":"Masha"}`)
		requireErrorBody(t, rec, http.StatusBadRequest, "create a family first")
		app.assertExpectations(t)

		app2 := newTestApp()
		app2.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		rec = app2.request(http.MethodPost, "/api/v1/children", `{"name":"   "}`)
		requireErrorBody(t, rec, http.StatusBadRequest, "name is required")
		app2.assertExpectations(t)
	})

	t.Run("update child name only", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, Name: "Masha", FamilyID: 7}, nil).Once()
		app.children.On("Update", mock.Anything, int64(2), mock.MatchedBy(func(p database.ChildParams) bool {
			return p.Name != nil && *p.Name == "New" && p.FamilyID == nil && p.UserID == nil
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/children/2", `{"name":"  New  ","family_id":99}`)

		require.Equal(t, http.StatusOK, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("update child of another family is hidden", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, FamilyID: 99}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/children/2", `{"name":"New"}`)

		requireErrorBody(t, rec, http.StatusNotFound, "no such child")
		app.assertExpectations(t)
	})

	t.Run("update invalid json", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, FamilyID: 7}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/children/2", `nope`)

		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("delete own child", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, FamilyID: 7}, nil).Once()
		app.children.On("Delete", mock.Anything, int64(2)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/children/2", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("delete child of another family is hidden", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(testFamily, nil).Once()
		app.children.On("GetById", mock.Anything, 2).Return(database.Child{ID: 2, FamilyID: 99}, nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/children/2", "")

		requireErrorBody(t, rec, http.StatusNotFound, "no such child")
		app.assertExpectations(t)
	})
}
