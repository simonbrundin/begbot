package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The auth middleware must reject unauthenticated requests before any token
// validation (and therefore before any network access) happens.
func TestAuthMiddleware_RejectsUnauthenticatedRequests(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		authHeader    string
		wantStatus    int
		wantNextCalls int
	}{
		{
			name:          "missing authorization header",
			method:        http.MethodGet,
			path:          "/api/listings",
			authHeader:    "",
			wantStatus:    http.StatusUnauthorized,
			wantNextCalls: 0,
		},
		{
			name:          "missing bearer prefix",
			method:        http.MethodGet,
			path:          "/api/listings",
			authHeader:    "some-token",
			wantStatus:    http.StatusUnauthorized,
			wantNextCalls: 0,
		},
		{
			name:          "wrong auth scheme",
			method:        http.MethodGet,
			path:          "/api/listings",
			authHeader:    "Basic dXNlcjpwYXNz",
			wantStatus:    http.StatusUnauthorized,
			wantNextCalls: 0,
		},
		{
			name:          "malformed jwt",
			method:        http.MethodGet,
			path:          "/api/listings",
			authHeader:    "Bearer not-a-jwt",
			wantStatus:    http.StatusUnauthorized,
			wantNextCalls: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// An empty URL keeps the tests off the network: every request in
			// this table is rejected before token validation runs.
			middleware := NewAuthMiddleware("", "")

			nextCalls := 0
			handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalls++
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if nextCalls != tc.wantNextCalls {
				t.Errorf("next handler calls = %d, want %d", nextCalls, tc.wantNextCalls)
			}
		})
	}
}

// GET /api/cron-jobs/status is intentionally public so frontend polling works
// without a session. Keep that exemption covered so it is not removed by
// accident.
func TestAuthMiddleware_AllowsPublicStatusEndpoint(t *testing.T) {
	middleware := NewAuthMiddleware("", "")

	nextCalls := 0
	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalls++
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/cron-jobs/status", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if nextCalls != 1 {
		t.Errorf("next handler calls = %d, want 1", nextCalls)
	}
}

// The public exemption is scoped to GET on the status path only; other methods
// on the same path must still require authentication.
func TestAuthMiddleware_PublicEndpointRequiresGet(t *testing.T) {
	middleware := NewAuthMiddleware("", "")

	nextCalls := 0
	handler := middleware.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalls++
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/cron-jobs/status", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if nextCalls != 0 {
		t.Errorf("next handler calls = %d, want 0", nextCalls)
	}
}
