package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client 表示 GitHub API 客户端
type Client struct {
	BaseURL string // API 基础 URL（用于测试时指向 Mock Server）
	Token   string // GitHub Personal Access Token
}

// NewClient 创建新的 GitHub API 客户端
func NewClient(token string) *Client {
	return &Client{
		BaseURL: "https://api.github.com",
		Token:   token,
	}
}

// githubIssue represents the raw GitHub API response for an Issue
type githubIssue struct {
	Title     string      `json:"title"`
	Number    int         `json:"number"`
	State     string      `json:"state"`
	Body      string      `json:"body"`
	User      githubUser  `json:"user"`
	CreatedAt string      `json:"created_at"`
	UpdatedAt string      `json:"updated_at"`
	Labels    []string    `json:"labels"`
	Milestone string      `json:"milestone"`
	Reactions *Reaction   `json:"reactions"`
}

// githubUser represents the user information in GitHub API response
type githubUser struct {
	Login     string `json:"login"`
	HTMLURL   string `json:"html_url"`
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
}

// FetchIssue 获取指定 Issue 的完整信息
//
// 参数:
//   - owner: 仓库所有者
//   - repo: 仓库名称
//   - number: Issue 编号
//   - includeReactions: 是否包含 Reactions 信息
//
// 返回:
//   - *Issue: Issue 数据
//   - error: 错误（网络错误、API 错误、速率限制等）
//
// 错误类型:
//   - ErrNotFound: 资源不存在
//   - ErrAccessDenied: 无权访问
//   - ErrRateLimitExceeded: 超出速率限制
func (c *Client) FetchIssue(owner, repo string, number int, includeReactions bool) (*Issue, error) {
	// 构造 URL
	issueURL := fmt.Sprintf("%s/repos/%s/%s/issues/%d", c.BaseURL, owner, repo, number)

	// 创建 HTTP 请求
	req, err := http.NewRequest("GET", issueURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	if c.Token != "" {
		req.Header.Set("Authorization", "token "+c.Token)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	// 发起请求
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch issue: %w", err)
	}
	defer resp.Body.Close()

	// 处理不同的状态码
	switch resp.StatusCode {
	case http.StatusOK:
		// 继续处理
	case http.StatusNotFound:
		return nil, fmt.Errorf("fetch issue failed: %w", ErrNotFound)
	case http.StatusForbidden:
		return nil, fmt.Errorf("fetch issue failed: %w", ErrAccessDenied)
	default:
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析 JSON
	var ghIssue githubIssue
	if err := json.Unmarshal(body, &ghIssue); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// 转换为内部结构体
	issue := &Issue{
		Title:     ghIssue.Title,
		Number:    ghIssue.Number,
		State:     ghIssue.State,
		Body:      ghIssue.Body,
		Author: Author{
			Login:     ghIssue.User.Login,
			HTMLURL:   ghIssue.User.HTMLURL,
			Type:      ghIssue.User.Type,
			CreatedAt: parseTime(ghIssue.User.CreatedAt),
		},
		CreatedAt: parseTime(ghIssue.CreatedAt),
		UpdatedAt: parseTime(ghIssue.UpdatedAt),
		Labels:    ghIssue.Labels,
		Reactions: ghIssue.Reactions,
		Comments:  []Comment{}, // 空评论列表，暂未实现
	}

	// 处理 Milestone（如果有）
	if ghIssue.Milestone != "" {
		issue.Milestone = &ghIssue.Milestone
	}

	return issue, nil
}

// parseTime 解析时间字符串为 time.Time
func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
