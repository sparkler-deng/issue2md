package parser

// URLType 表示 GitHub 资源类型
type URLType int

const (
	// TypeUnknown 表示未知类型
	TypeUnknown URLType = iota

	// TypeIssue 表示 Issue
	TypeIssue

	// TypePull 表示 Pull Request
	TypePull

	// TypeDiscussion 表示 Discussion
	TypeDiscussion
)

// String 返回类型的字符串表示
func (t URLType) String() string {
	switch t {
	case TypeIssue:
		return "issue"
	case TypePull:
		return "pull"
	case TypeDiscussion:
		return "discussion"
	default:
		return "unknown"
	}
}

// ParsedURL 表示解析后的 URL 信息
type ParsedURL struct {
	Type     URLType // 资源类型
	Owner    string  // 仓库所有者
	Repo     string  // 仓库名称
	Number   int     // Issue/PR/Discussion 编号
	Original string  // 原始 URL
}
