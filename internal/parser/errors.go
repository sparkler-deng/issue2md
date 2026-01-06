package parser

import "errors"

// 错误定义
var (
	// ErrInvalidURLFormat 表示 URL 格式无效
	ErrInvalidURLFormat = errors.New("invalid URL format")

	// ErrUnsupportedURLType 表示不支持的 URL 类型
	ErrUnsupportedURLType = errors.New("unsupported URL type")
)
