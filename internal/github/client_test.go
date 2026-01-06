package github

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchIssue(t *testing.T) {
	// 创建 Mock Server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求路径
		if r.URL.Path != "/repos/owner/repo/issues/123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}

		// 返回模拟的 Issue JSON 响应
		mockIssue := map[string]interface{}{
			"title":  "Test Issue Title",
			"number": 123,
			"state":  "open",
			"body":   "This is a test issue body",
			"user": map[string]interface{}{
				"login":     "testuser",
				"html_url":  "https://github.com/testuser",
				"type":      "User",
				"created_at": "2020-01-01T00:00:00Z",
			},
			"created_at": "2024-01-01T00:00:00Z",
			"updated_at": "2024-01-02T00:00:00Z",
			"labels":     []string{"bug", "enhancement"},
			"milestone":  "v1.0",
			"reactions": map[string]interface{}{
				"total_count": 5,
				"+1":          3,
				"-1":          0,
				"laugh":       1,
				"hooray":      1,
				"confused":    0,
				"heart":       0,
				"rocket":      0,
				"eyes":        0,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockIssue)
	}))
	defer mockServer.Close()

	// 创建 Client 并配置为使用 Mock Server
	client := NewClient("")
	client.BaseURL = mockServer.URL

	// 测试获取 Issue
	issue, err := client.FetchIssue("owner", "repo", 123, true)
	if err != nil {
		t.Fatalf("FetchIssue() error = %v", err)
	}

	// 验证返回的数据
	if issue.Title != "Test Issue Title" {
		t.Errorf("Title = %s, want %s", issue.Title, "Test Issue Title")
	}

	if issue.Number != 123 {
		t.Errorf("Number = %d, want %d", issue.Number, 123)
	}

	if issue.State != "open" {
		t.Errorf("State = %s, want %s", issue.State, "open")
	}

	if issue.Author.Login != "testuser" {
		t.Errorf("Author.Login = %s, want %s", issue.Author.Login, "testuser")
	}

	if issue.Reactions == nil || issue.Reactions.TotalCount != 5 {
		t.Errorf("Reactions.TotalCount = %d, want %d", getReactionTotal(issue.Reactions), 5)
	}
}

// 辅助函数：安全获取 Reactions 总数
func getReactionTotal(r *Reaction) int {
	if r == nil {
		return 0
	}
	return r.TotalCount
}

func TestFetchIssue_NotFound(t *testing.T) {
	// 创建 Mock Server 返回 404
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	client := NewClient("")
	client.BaseURL = mockServer.URL

	_, err := client.FetchIssue("owner", "repo", 999, false)
	if err == nil {
		t.Fatal("FetchIssue() expected error for 404, got nil")
	}

	// 验证错误类型
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want %v", err, ErrNotFound)
	}
}

func TestFetchIssue_AccessDenied(t *testing.T) {
	// 创建 Mock Server 返回 403
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer mockServer.Close()

	client := NewClient("")
	client.BaseURL = mockServer.URL

	_, err := client.FetchIssue("owner", "repo", 123, false)
	if err == nil {
		t.Fatal("FetchIssue() expected error for 403, got nil")
	}

	// 验证错误类型
	if !errors.Is(err, ErrAccessDenied) {
		t.Errorf("error = %v, want %v", err, ErrAccessDenied)
	}
}
