//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"testing"
	"time"
)

func TestLocalDeployment(t *testing.T) {
	base := os.Getenv("HILLTALK_INTEGRATION_BASE_URL")
	if base == "" {
		base = "http://127.0.0.1:8080/api/v1"
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Timeout: 15 * time.Second, Jar: jar}
	requestJSON(t, client, http.MethodPost, base+"/auth/login", map[string]any{
		"username": "202300450154",
		"password": "202300450154",
	}, http.StatusOK)

	post := requestJSON(t, client, http.MethodPost, base+"/posts", map[string]any{
		"channel": "campus-life",
		"title":   "automated integration test post",
		"content": "This is a complete post body created by the local integration test.",
		"tags":    []string{"integration-test"},
	}, http.StatusCreated)
	id := int64(post["id"].(float64))
	requestJSON(t, client, http.MethodPost, fmt.Sprintf("%s/posts/%d/like", base, id), nil, http.StatusOK)

	ticket := requestJSON(t, client, http.MethodPost, base+"/uploads/presign", map[string]any{
		"kind": "post", "filename": "integration.png",
	}, http.StatusOK)
	uploadReq, _ := http.NewRequest(http.MethodPut, ticket["uploadUrl"].(string), bytes.NewBufferString("hilltalk integration upload"))
	uploadReq.Header.Set("Content-Type", "image/png")
	uploadResp, err := client.Do(uploadReq)
	if err != nil {
		t.Fatal(err)
	}
	uploadResp.Body.Close()
	if uploadResp.StatusCode != http.StatusOK {
		t.Fatalf("upload returned %d", uploadResp.StatusCode)
	}

	downloadResp, err := client.Get(ticket["publicUrl"].(string))
	if err != nil {
		t.Fatal(err)
	}
	defer downloadResp.Body.Close()
	body, _ := io.ReadAll(downloadResp.Body)
	if string(body) != "hilltalk integration upload" {
		t.Fatalf("unexpected object body %q", body)
	}
}

func requestJSON(t *testing.T, client *http.Client, method, url string, body any, want int) map[string]any {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, url, reader)
	req.Header.Set("Content-Type", "application/json")
	if method != http.MethodGet && method != http.MethodHead {
		for _, cookie := range client.Jar.Cookies(req.URL) {
			if cookie.Name == "hilltalk_csrf" {
				req.Header.Set("X-CSRF-Token", cookie.Value)
			}
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		t.Fatalf("%s %s returned %d: %s", method, url, resp.StatusCode, raw)
	}
	result := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
	}
	return result
}
