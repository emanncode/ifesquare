package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/emanncode/ifesquare/backend/internal/auth"
	"github.com/emanncode/ifesquare/backend/internal/db"
	"github.com/go-chi/chi/v5"
)

func TestMountedInvestigatorRouteRequiresAuthenticatedOwner(t *testing.T) {
	t.Setenv("INVESTIGATOR_AI_PROVIDER", "disabled")
	if err := db.Init(filepath.Join(t.TempDir(), "investigator_route_test.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	const secret = "integration-test-signing-key"
	auth.SetJWTSecret(secret)

	ownerID := insertRouteTestUser(t, "route-owner@test", "owner", nil)
	staffOwnerID := ownerID
	staffID := insertRouteTestUser(t, "route-staff@test", "staff", &staffOwnerID)
	ownerToken := routeTestToken(t, secret, ownerID, "route-owner@test")
	staffToken := routeTestToken(t, secret, staffID, "route-staff@test")

	router := chi.NewRouter()
	router.Group(func(r chi.Router) {
		r.Use(auth.Middleware)
		registerInvestigatorRoute(r)
	})

	for _, test := range []struct {
		name       string
		token      string
		wantStatus int
	}{
		{name: "owner succeeds", token: ownerToken, wantStatus: http.StatusOK},
		{name: "staff is forbidden despite owner scope", token: staffToken, wantStatus: http.StatusForbidden},
		{name: "missing cookie is unauthorized", wantStatus: http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/investigator/analyze", nil)
			if test.token != "" {
				request.AddCookie(&http.Cookie{Name: "token", Value: test.token})
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", test.wantStatus, response.Code, response.Body.String())
			}
			if test.wantStatus == http.StatusOK && response.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("analysis response must not be cached")
			}
		})
	}
}

func insertRouteTestUser(t *testing.T, email, role string, ownerID *int64) int64 {
	t.Helper()
	var result sql.Result
	var err error
	if ownerID == nil {
		result, err = db.DB.Exec("INSERT INTO users (email, password_hash, role, active) VALUES (?, 'hash', ?, 1)", email, role)
	} else {
		result, err = db.DB.Exec("INSERT INTO users (email, password_hash, role, owner_id, active) VALUES (?, 'hash', ?, ?, 1)", email, role, *ownerID)
	}
	if err != nil {
		t.Fatal(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func routeTestToken(t *testing.T, secret string, userID int64, email string) string {
	t.Helper()
	token, err := auth.IssueToken([]byte(secret), userID, email, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return token
}
