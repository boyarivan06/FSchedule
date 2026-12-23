package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const testUserID int64 = 1

type testApp struct {
	users    *mockUserStore
	children *mockChildStore
	events   *mockEventStore
	families *mockFamilyStore
	router   http.Handler
	token    string
}

func newTestApp() *testApp {
	token, err := generateToken(testUserID, "tester")
	if err != nil {
		panic(err)
	}
	app := &testApp{
		users:    &mockUserStore{},
		children: &mockChildStore{},
		events:   &mockEventStore{},
		families: &mockFamilyStore{},
		token:    token,
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := &Handler{
		store: &dataStore{
			Users:    app.users,
			Children: app.children,
			Events:   app.events,
			Families: app.families,
		},
		logger: logger,
	}
	app.router = NewRouter(handler, logger)
	return app
}

func (a *testApp) assertExpectations(t *testing.T) {
	t.Helper()
	a.users.AssertExpectations(t)
	a.children.AssertExpectations(t)
	a.events.AssertExpectations(t)
	a.families.AssertExpectations(t)
}

// request выполняет HTTP-запрос через настоящий роутер (с middleware),
// не обращаясь к реальной БД: все репозитории подменены моками.
func (a *testApp) request(method, target, body string) *httptest.ResponseRecorder {
	return a.requestWithToken(method, target, body, a.token)
}

func (a *testApp) requestWithToken(method, target, body, token string) *httptest.ResponseRecorder {
	var reader io.Reader = http.NoBody
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result), "body: %s", rec.Body.String())
	return result
}

func requireErrorBody(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	require.Equal(t, status, rec.Code, "body: %s", rec.Body.String())
	body := decodeBody[ErrorResponse](t, rec)
	require.Equal(t, message, body.Error)
}
