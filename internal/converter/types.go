package converter

// Options 转换选项
type Options struct {
	// EnableReactions 是否包含 Reactions 信息
	EnableReactions bool

	// EnableUserLinks 是否将用户名渲染为链接
	// true: [@username](https://github.com/username)
	// false: @username
	EnableUserLinks bool

	// IncludeYAMLFront 是否包含 YAML Front Matter（默认 true）
	IncludeYAMLFront bool

	// DateFormat 时间格式（默认 "2006-01-02 15:04:05 UTC"）
	// 使用 Go 的参考时间格式：Mon Jan 2 15:04:05 MST 2006
	DateFormat string
}
