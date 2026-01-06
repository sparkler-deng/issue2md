package parser

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// splitAndValidatePath 解析 URL 并验证基础格式
// 返回: 解析后的 URL 对象、路径片段数组、错误
func splitAndValidatePath(rawURL string) (*url.URL, []string, error) {
	// 解析 URL
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidURLFormat, err)
	}

	// 检查是否为有效的 URL（必须有 scheme 和 host）
	if u.Scheme == "" || u.Host == "" {
		return nil, nil, fmt.Errorf("%w: missing scheme or host", ErrInvalidURLFormat)
	}

	// 检查是否为 github.com
	if u.Host != "github.com" {
		return nil, nil, fmt.Errorf("%w: expected github.com, got %s", ErrUnsupportedURLType, u.Host)
	}

	// 分割路径: /owner/repo/type/number
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 3 {
		return nil, nil, fmt.Errorf("%w: path too short", ErrUnsupportedURLType)
	}

	return u, parts, nil
}

// ParseURL 解析 GitHub URL 并识别类型
//
// 支持格式：
//   - https://github.com/owner/repo/issues/123
//   - https://github.com/owner/repo/pull/456
//   - https://github.com/owner/repo/discussions/789
//
// 返回:
//   - *ParsedURL: 解析后的 URL 信息
//   - error: 如果 URL 格式无效或不支持
//
// 错误:
//   - ErrInvalidURLFormat: URL 格式无效
//   - ErrUnsupportedURLType: 不支持的 URL 类型
func ParseURL(rawURL string) (*ParsedURL, error) {
	_, parts, err := splitAndValidatePath(rawURL)
	if err != nil {
		return nil, err
	}

	owner := parts[0]
	repo := parts[1]
	resourceType := parts[2]

	// 根据资源类型判断
	var urlType URLType
	var number int

	switch resourceType {
	case "issues":
		if len(parts) != 4 {
			return nil, fmt.Errorf("%w: issues URL must have number", ErrUnsupportedURLType)
		}
		urlType = TypeIssue
		number, err = strconv.Atoi(parts[3])
		if err != nil {
			return nil, fmt.Errorf("%w: invalid issue number: %v", ErrInvalidURLFormat, err)
		}

	case "pull":
		if len(parts) != 4 {
			return nil, fmt.Errorf("%w: pull URL must have number", ErrUnsupportedURLType)
		}
		urlType = TypePull
		number, err = strconv.Atoi(parts[3])
		if err != nil {
			return nil, fmt.Errorf("%w: invalid pull number: %v", ErrInvalidURLFormat, err)
		}

	case "discussions":
		if len(parts) != 4 {
			return nil, fmt.Errorf("%w: discussions URL must have number", ErrUnsupportedURLType)
		}
		urlType = TypeDiscussion
		number, err = strconv.Atoi(parts[3])
		if err != nil {
			return nil, fmt.Errorf("%w: invalid discussion number: %v", ErrInvalidURLFormat, err)
		}

	default:
		return nil, fmt.Errorf("%w: unsupported resource type: %s", ErrUnsupportedURLType, resourceType)
	}

	return &ParsedURL{
		Type:     urlType,
		Owner:    owner,
		Repo:     repo,
		Number:   number,
		Original: rawURL,
	}, nil
}
