package github

import "errors"

// 错误定义
var (
	// ErrNotFound 表示资源不存在（404）
	ErrNotFound = errors.New("resource not found")

	// ErrAccessDenied 表示访问被拒绝（403 或 401）
	ErrAccessDenied = errors.New("access denied")

	// ErrRateLimitExceeded 表示超出 API 速率限制
	ErrRateLimitExceeded = errors.New("API rate limit exceeded")
)
