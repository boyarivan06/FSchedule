package api

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/stretchr/testify/require"
)

func TestUsersListEndpoint(t *testing.T) {
	t.Run("filters by username", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.UserParams) bool {
			return p.UserName != nil && *p.UserName == "alice"
		})).Return([]database.User{{ID: 1, Username: "alice"}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/users?username=alice", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, []database.User{{ID: 1, Username: "alice"}}, decodeBody[[]database.User](t, rec))
		app.assertExpectations(t)
	})

	t.Run("without filter passes empty params", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetManyByParams", mock.Anything, mock.MatchedBy(func(p database.UserParams) bool {
			return p.UserName == nil
		})).Return([]database.User{{ID: 1, Username: "alice"}, {ID: 2, Username: "bob"}}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/users", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Len(t, decodeBody[[]database.User](t, rec), 2)
		app.assertExpectations(t)
	})

	t.Run("repository error returns 500", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetManyByParams", mock.Anything, mock.Anything).Return(nil, errors.New("db is down")).Once()

		rec := app.request(http.MethodGet, "/api/v1/users", "")

		requireErrorBody(t, rec, http.StatusInternalServerError, "error getting users")
		app.assertExpectations(t)
	})
}

func TestUserGetEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 7).Return(database.User{ID: 7, Username: "alice"}, nil).Once()

		rec := app.request(http.MethodGet, "/api/v1/users/7", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, database.User{ID: 7, Username: "alice"}, decodeBody[database.User](t, rec))
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodGet, "/api/v1/users/abc", "")

		requireErrorBody(t, rec, http.StatusBadRequest, "invalid user id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 404).Return(database.User{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodGet, "/api/v1/users/404", "")

		requireErrorBody(t, rec, http.StatusNotFound, "user not found")
		app.assertExpectations(t)
	})
}

func TestUserCreateEndpoint(t *testing.T) {
	t.Run("json body", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(database.User{}, sql.ErrNoRows).Once()
		app.users.On("Create", mock.Anything, mock.MatchedBy(func(u database.User) bool {
			return u.Username == "alice"
		})).Return(database.User{ID: 10, Username: "alice"}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/users", `{"username":"  alice  "}`)

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, database.User{ID: 10, Username: "alice"}, decodeBody[database.User](t, rec))
		app.assertExpectations(t)
	})

	t.Run("query parameter is supported too", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "bob").Return(database.User{}, sql.ErrNoRows).Once()
		app.users.On("Create", mock.Anything, mock.MatchedBy(func(u database.User) bool {
			return u.Username == "bob"
		})).Return(database.User{ID: 11, Username: "bob"}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/users?username=bob", "")

		require.Equal(t, http.StatusCreated, rec.Code)
		require.Equal(t, "bob", decodeBody[database.User](t, rec).Username)
		app.assertExpectations(t)
	})

	t.Run("missing username", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodPost, "/api/v1/users", `{"username":"   "}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "username is required")
		app.assertExpectations(t)
	})

	t.Run("duplicate username", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(database.User{ID: 1, Username: "alice"}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/users", `{"username":"alice"}`)

		requireErrorBody(t, rec, http.StatusConflict, "such user is already created")
		app.assertExpectations(t)
	})

	t.Run("repository create error returns 500", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(database.User{}, sql.ErrNoRows).Once()
		app.users.On("Create", mock.Anything, mock.Anything).Return(database.User{}, errors.New("insert failed")).Once()

		rec := app.request(http.MethodPost, "/api/v1/users", `{"username":"alice"}`)

		requireErrorBody(t, rec, http.StatusInternalServerError, "error creating user")
		app.assertExpectations(t)
	})
}

func TestUserUpdateEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 7).Return(database.User{ID: 7, Username: "old"}, nil).Once()
		app.users.On("GetByUsername", mock.Anything, "new").Return(database.User{}, sql.ErrNoRows).Once()
		app.users.On("Update", mock.Anything, int64(7), mock.MatchedBy(func(p database.UserParams) bool {
			return p.UserName != nil && *p.UserName == "new"
		})).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/users/7", `{"username":"new"}`)

		require.Equal(t, http.StatusOK, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("username already exists", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 7).Return(database.User{ID: 7, Username: "old"}, nil).Once()
		app.users.On("GetByUsername", mock.Anything, "taken").Return(database.User{ID: 9, Username: "taken"}, nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/users/7", `{"username":"taken"}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "user exists")
		app.assertExpectations(t)
	})

	t.Run("same username is allowed", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 7).Return(database.User{ID: 7, Username: "same"}, nil).Once()
		app.users.On("GetByUsername", mock.Anything, "same").Return(database.User{ID: 7, Username: "same"}, nil).Once()
		app.users.On("Update", mock.Anything, int64(7), mock.Anything).Return(nil).Once()

		rec := app.request(http.MethodPatch, "/api/v1/users/7", `{"username":"same"}`)

		require.Equal(t, http.StatusOK, rec.Code)
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodPatch, "/api/v1/users/7", `{"username":`)

		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodPatch, "/api/v1/users/abc", `{"username":"new"}`)

		requireErrorBody(t, rec, http.StatusBadRequest, "invalid user id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 404).Return(database.User{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodPatch, "/api/v1/users/404", `{"username":"new"}`)

		requireErrorBody(t, rec, http.StatusNotFound, "no such user")
		app.assertExpectations(t)
	})
}

func TestUserDeleteEndpoint(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 7).Return(database.User{ID: 7, Username: "alice"}, nil).Once()
		app.users.On("Delete", mock.Anything, int64(7)).Return(nil).Once()

		rec := app.request(http.MethodDelete, "/api/v1/users/7", "")

		require.Equal(t, http.StatusNoContent, rec.Code)
		require.Empty(t, rec.Body.String())
		app.assertExpectations(t)
	})

	t.Run("invalid id", func(t *testing.T) {
		app := newTestApp()

		rec := app.request(http.MethodDelete, "/api/v1/users/abc", "")

		requireErrorBody(t, rec, http.StatusBadRequest, "invalid user id")
		app.assertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 404).Return(database.User{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodDelete, "/api/v1/users/404", "")

		requireErrorBody(t, rec, http.StatusNotFound, "no such user")
		app.assertExpectations(t)
	})

	t.Run("delete error", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetById", mock.Anything, 7).Return(database.User{ID: 7, Username: "alice"}, nil).Once()
		app.users.On("Delete", mock.Anything, int64(7)).Return(errors.New("delete failed")).Once()

		rec := app.request(http.MethodDelete, "/api/v1/users/7", "")

		requireErrorBody(t, rec, http.StatusInternalServerError, "error deleting user")
		app.assertExpectations(t)
	})
}
