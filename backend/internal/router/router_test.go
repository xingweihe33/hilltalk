package router_test

import (
	"bytes"
	"encoding/json"
	"hilltalk/backend/config"
	"hilltalk/backend/internal/repository/memory"
	"hilltalk/backend/internal/router"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testRouter() http.Handler {
	cfg := config.Config{Mode: "test", SessionTTL: time.Hour, RateLimitPerMin: 1000, AllowRegistration: true, MaxBodyBytes: 1048576, CurrentSemester: "2026-2027-1"}
	store := memory.New()
	return router.New(cfg, store, store, nil, nil)
}

func TestSystemInfoIsPublic(t *testing.T) {
	h := testRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/system/info", nil)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("system info returned %d: %s", response.Code, response.Body.String())
	}
	var info map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"service":         "hilltalk-api",
		"version":         "1.1.0",
		"mode":            "test",
		"currentSemester": "2026-2027-1",
	}
	for key, value := range expected {
		if info[key] != value {
			t.Fatalf("system info %q = %v, want %q", key, info[key], value)
		}
	}
}

func TestFrontendCompatibleLists(t *testing.T) {
	h := testRouter()
	for _, path := range []string{"/api/v1/posts", "/api/v1/review-objects?type=course", "/api/v1/news", "/api/v1/rankings?type=critic&period=semester"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		h.ServeHTTP(response, req)
		if response.Code != http.StatusOK {
			t.Fatalf("%s returned %d: %s", path, response.Code, response.Body.String())
		}
		var value []any
		if err := json.Unmarshal(response.Body.Bytes(), &value); err != nil {
			t.Fatalf("%s must return a top-level array: %v", path, err)
		}
		if len(value) == 0 {
			t.Fatalf("%s returned an empty seed list", path)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	response := httptest.NewRecorder()
	h.ServeHTTP(response, req)
	var posts []map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &posts); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"id", "channel", "title", "excerpt", "author", "time", "tags", "likes", "comments", "liked"} {
		if _, ok := posts[0][field]; !ok {
			t.Errorf("post is missing frontend field %q", field)
		}
	}
}

func TestRegisterPublishAndProfile(t *testing.T) {
	h := testRouter()
	register := []byte(`{"username":"student01","password":"safe-password","nickname":"新同学"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(register))
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, req)
	if response.Code != http.StatusCreated {
		t.Fatalf("register returned %d: %s", response.Code, response.Body.String())
	}
	cookies := response.Result().Cookies()
	if len(cookies) < 2 {
		t.Fatalf("register did not set session cookies")
	}
	csrf := ""
	for _, value := range cookies {
		if value.Name == "hilltalk_csrf" {
			csrf = value.Value
		}
	}
	if csrf == "" {
		t.Fatal("register did not set CSRF cookie")
	}

	payload := []byte(`{"type":"post","title":"一条测试帖子","content":"这是一段满足最短长度要求的测试帖子正文。"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/content", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	for _, value := range cookies {
		req.AddCookie(value)
	}
	req.Header.Set("X-CSRF-Token", csrf)
	response = httptest.NewRecorder()
	h.ServeHTTP(response, req)
	if response.Code != http.StatusCreated {
		t.Fatalf("publish returned %d: %s", response.Code, response.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(response.Body.Bytes(), &created)
	for _, field := range []string{"id", "type", "title", "content"} {
		if _, ok := created[field]; !ok {
			t.Errorf("compatibility response is missing %q", field)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	for _, value := range cookies {
		req.AddCookie(value)
	}
	response = httptest.NewRecorder()
	h.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("me returned %d: %s", response.Code, response.Body.String())
	}
	var me map[string]any
	_ = json.Unmarshal(response.Body.Bytes(), &me)
	for _, field := range []string{"profile", "privacy", "stats", "notifications"} {
		if _, ok := me[field]; !ok {
			t.Errorf("profile response is missing %q", field)
		}
	}
}
