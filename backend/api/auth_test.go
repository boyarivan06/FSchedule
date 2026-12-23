package api

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"FSchedule/api/mock"
	"FSchedule/database"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestRegisterEndpoint(t *testing.T) {
	t.Run("creates user with bcrypt hash and returns token", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(database.User{}, sql.ErrNoRows).Once()
		app.users.On("Create", mock.Anything, mock.MatchedBy(func(u database.User) bool {
			return u.Username == "alice" &&
				u.PasswordHash != "secret" &&
				bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("secret")) == nil
		})).Return(database.User{ID: 5, Username: "alice"}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/auth/register", `{"username":"alice","password":"secret"}`)

		require.Equal(t, http.StatusCreated, rec.Code)
		resp := decodeBody[authResponse](t, rec)
		require.NotEmpty(t, resp.Token)
		require.Equal(t, "alice", resp.User.Username)
		require.NotContains(t, rec.Body.String(), "password_hash")
		claims, err := validateToken(resp.Token)
		require.NoError(t, err)
		require.Equal(t, int64(5), claims.UserID)
		app.assertExpectations(t)
	})

	t.Run("duplicate username", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(database.User{ID: 5, Username: "alice"}, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/auth/register", `{"username":"alice","password":"secret"}`)

		requireErrorBody(t, rec, http.StatusConflict, "username already exists")
		app.assertExpectations(t)
	})

	t.Run("missing fields", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/auth/register", `{"username":"alice"}`)
		requireErrorBody(t, rec, http.StatusBadRequest, "username and password are required")
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/auth/register", `{"username":`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})
}

func TestLoginEndpoint(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	require.NoError(t, err)
	user := database.User{ID: 5, Username: "alice", PasswordHash: string(hash)}

	t.Run("success", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(user, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/auth/login", `{"username":"alice","password":"secret"}`)

		require.Equal(t, http.StatusOK, rec.Code)
		resp := decodeBody[authResponse](t, rec)
		req, err := validateToken(resp.Token)
		require.NoError(t, err)
		require.Equal(t, int64(5), req.UserID)
		require.Equal(t, "alice", resp.User.Username)
		app.assertExpectations(t)
	})

	t.Run("wrong password", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "alice").Return(user, nil).Once()

		rec := app.request(http.MethodPost, "/api/v1/auth/login", `{"username":"alice","password":"wrong"}`)

		requireErrorBody(t, rec, http.StatusUnauthorized, "invalid username or password")
		app.assertExpectations(t)
	})

	t.Run("unknown user", func(t *testing.T) {
		app := newTestApp()
		app.users.On("GetByUsername", mock.Anything, "nobody").Return(database.User{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodPost, "/api/v1/auth/login", `{"username":"nobody","password":"secret"}`)

		requireErrorBody(t, rec, http.StatusUnauthorized, "invalid username or password")
		app.assertExpectations(t)
	})

	t.Run("invalid json", func(t *testing.T) {
		app := newTestApp()
		rec := app.request(http.MethodPost, "/api/v1/auth/login", `nope`)
		requireErrorBody(t, rec, http.StatusBadRequest, "invalid json")
		app.assertExpectations(t)
	})
}

func TestAuthMiddleware(t *testing.T) {
	expiredClaims := Claims{
		UserID:   1,
		Username: "tester",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			Issuer:    tokenIssuer,
		},
	}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString(jwtSecret())
	require.NoError(t, err)

	cases := []struct {
		name  string
		token string
	}{
		{name: "missing token", token: ""},
		{name: "invalid token", token: "not-a-token"},
		{name: "expired token", token: expired},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := newTestApp()
			rec := app.requestWithToken(http.MethodGet, "/api/v1/families", "", tc.token)
			requireErrorBody(t, rec, http.StatusUnauthorized, "unauthorized")
			app.assertExpectations(t)
		})
	}

	t.Run("valid token reaches handler", func(t *testing.T) {
		app := newTestApp()
		app.families.On("GetByAdminID", mock.Anything, testUserID).Return(database.Family{}, sql.ErrNoRows).Once()

		rec := app.request(http.MethodGet, "/api/v1/families", "")

		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "[]", string(rec.Body.Bytes()[:2]))
		app.assertExpectations(t)
	})
}
