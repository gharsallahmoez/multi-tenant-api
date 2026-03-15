//go:build e2e

package tests

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gharsallahmoez/multi-tenant-api/internal/auth"
	"github.com/gharsallahmoez/multi-tenant-api/internal/router"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/gharsallahmoez/multi-tenant-api/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func login(t *testing.T, srv *httptest.Server, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	resp, err := http.Post(srv.URL+"/auth/login", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	var result map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	return result["token"]
}

func doReq(method, url, token string, body []byte) (*http.Response, error) {
	var r *http.Request
	if body != nil {
		r, _ = http.NewRequest(method, url, bytes.NewReader(body))
	} else {
		r, _ = http.NewRequest(method, url, nil)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Content-Type", "application/json")
	return http.DefaultClient.Do(r)
}

func TestAuthEndpoints(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	tests := []struct {
		name       string
		payload    string
		wantStatus int
	}{
		{"Success", `{"email":"admin@tenant1.com","password":"password"}`, http.StatusOK},
		{"WrongPassword", `{"email":"admin@tenant1.com","password":"wrong"}`, http.StatusUnauthorized},
		{"NonexistentUser", `{"email":"nobody@test.com","password":"x"}`, http.StatusUnauthorized},
		{"EmptyBody", `{}`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, _ := doReq("POST", srv.URL+"/auth/login", "", []byte(tt.payload))
			defer resp.Body.Close()
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestTenantIsolation(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	t1AdminToken := login(t, srv, "admin@tenant1.com", "password")
	t2AdminToken := login(t, srv, "admin@tenant2.com", "password")

	tests := []struct {
		name       string
		method     string
		urlPath    string
		token      string
		body       string
		wantStatus int
	}{
		{"T1 Admin Cannot Access T2", "GET", "/tenants/tenant-2/projects", t1AdminToken, "", http.StatusForbidden},
		{"T2 Admin Cannot Delete T1 Proj", "DELETE", "/tenants/tenant-1/projects/proj-1", t2AdminToken, "", http.StatusForbidden},
		{"T1 Admin Cannot Create In T2", "POST", "/tenants/tenant-2/projects", t1AdminToken, `{"name":"Sneaky"}`, http.StatusForbidden},
		{"T1 Admin Cannot Get T2 Proj", "GET", "/tenants/tenant-2/projects/proj-3", t1AdminToken, "", http.StatusForbidden},
		{"No Token", "GET", "/tenants/tenant-1/projects", "", "", http.StatusUnauthorized},
		{"Invalid Token", "GET", "/tenants/tenant-1/projects", "garbage", "", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, _ := doReq(tt.method, srv.URL+tt.urlPath, tt.token, []byte(tt.body))
			defer resp.Body.Close()
			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestRBAC_And_Projects(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	adminToken := login(t, srv, "admin@tenant1.com", "password")
	viewerToken := login(t, srv, "viewer@tenant1.com", "password")

	t.Run("Viewer Can List Projects", func(t *testing.T) {
		resp, _ := doReq("GET", srv.URL+"/tenants/tenant-1/projects", viewerToken, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Viewer Cannot Create Project", func(t *testing.T) {
		resp, _ := doReq("POST", srv.URL+"/tenants/tenant-1/projects", viewerToken, []byte(`{"name":"Nope"}`))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("Viewer Cannot Delete Project", func(t *testing.T) {
		resp, _ := doReq("DELETE", srv.URL+"/tenants/tenant-1/projects/proj-1", viewerToken, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})

	t.Run("Admin Can Create Project", func(t *testing.T) {
		resp, _ := doReq("POST", srv.URL+"/tenants/tenant-1/projects", adminToken, []byte(`{"name":"New Project"}`))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var env map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&env)

		// Parse the envelope
		data, ok := env["data"].(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "New Project", data["name"])
	})

	t.Run("Admin Can Delete Project", func(t *testing.T) {
		resp, _ := doReq("DELETE", srv.URL+"/tenants/tenant-1/projects/proj-1", adminToken, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNoContent, resp.StatusCode)

		resp2, _ := doReq("GET", srv.URL+"/tenants/tenant-1/projects/proj-1", adminToken, nil)
		defer resp2.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp2.StatusCode)
	})

	t.Run("Project Not Found", func(t *testing.T) {
		resp, _ := doReq("GET", srv.URL+"/tenants/tenant-1/projects/nonexistent", adminToken, nil)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Create Empty Name", func(t *testing.T) {
		resp, _ := doReq("POST", srv.URL+"/tenants/tenant-1/projects", adminToken, []byte(`{"name":""}`))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestHealth(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	resp, _ := http.Get(srv.URL + "/health")
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func setupTestServer(t *testing.T) *httptest.Server {
	db, err := store.NewSQLiteDB(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	require.NoError(t, store.Init(db, "../sql", log))

	require.NoError(t, store.Seed(db, "../seed/data.json", log))

	userRepo := store.NewUserRepository(db)
	projectRepo := store.NewProjectRepository(db)
	jwtSvc := auth.NewJWTService("test-secret", 24)

	authSvc := service.NewAuthService(userRepo, jwtSvc, log)
	projectSvc := service.NewProjectService(projectRepo, log)

	r := router.New(authSvc, projectSvc, jwtSvc, log)
	return httptest.NewServer(r)
}
