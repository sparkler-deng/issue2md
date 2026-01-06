package github

import "time"

// Author 表示 GitHub 用户
type Author struct {
	Login     string    `json:"login"`      // 用户名
	HTMLURL   string    `json:"html_url"`   // GitHub 主页 URL
	Type      string    `json:"type"`       // 用户类型 (User/Bot)
	CreatedAt time.Time `json:"created_at"` // 账户创建时间
}

// Reaction 表示 Reactions 统计
type Reaction struct {
	TotalCount int `json:"total_count"` // 总数
	PlusOne    int `json:"+1"`          // 👍
	MinusOne   int `json:"-1"`          // 👎
	Laugh      int `json:"laugh"`       // 😄
	Hooray     int `json:"hooray"`      // 🎉
	Confused   int `json:"confused"`    // 😲
	Heart      int `json:"heart"`       // ❤️
	Rocket     int `json:"rocket"`      // 🚀
	Eyes       int `json:"eyes"`        // 👀
}

// Comment 表示通用评论
type Comment struct {
	Author    Author     `json:"author"`                // 评论作者
	Body      string     `json:"body"`                  // 评论内容
	CreatedAt time.Time  `json:"created_at"`            // 创建时间
	UpdatedAt time.Time  `json:"updated_at"`            // 更新时间
	Reactions *Reaction  `json:"reactions,omitempty"`   // Reactions（可选）
	IsAnswer  bool       `json:"is_answer,omitempty"`   // 是否为 Discussion 的答案（可选）
}

// Issue 表示 GitHub Issue
type Issue struct {
	Title      string     `json:"title"`                 // Issue 标题
	Number     int        `json:"number"`                // Issue 编号
	State      string     `json:"state"`                 // 状态 (open/closed)
	Author     Author     `json:"author"`                // 作者
	Body       string     `json:"body"`                  // 正文内容
	CreatedAt  time.Time  `json:"created_at"`            // 创建时间
	UpdatedAt  time.Time  `json:"updated_at"`            // 更新时间
	Comments   []Comment  `json:"comments"`              // 评论列表
	Reactions  *Reaction  `json:"reactions,omitempty"`   // Reactions（可选）
	Labels     []string   `json:"labels"`                // 标签列表
	Milestone  *string    `json:"milestone,omitempty"`   // 里程碑（可选）
}

// PullRequest 表示 GitHub Pull Request
type PullRequest struct {
	Title        string      `json:"title"`                  // PR 标题
	Number       int         `json:"number"`                 // PR 编号
	State        string      `json:"state"`                  // 状态 (open/closed)
	Author       Author      `json:"author"`                 // 作者
	Body         string      `json:"body"`                   // 描述内容
	CreatedAt    time.Time   `json:"created_at"`             // 创建时间
	UpdatedAt    time.Time   `json:"updated_at"`             // 更新时间
	MergedAt     *time.Time  `json:"merged_at,omitempty"`    // 合并时间（可选）
	MergedBy     *Author     `json:"merged_by,omitempty"`    // 合并者（可选）
	Comments     []Comment   `json:"comments"`               // 评论列表（包含 General 和 Review Comments）
	Reactions    *Reaction   `json:"reactions,omitempty"`    // Reactions（可选）
	Additions    int         `json:"additions"`              // 新增行数
	Deletions    int         `json:"deletions"`              // 删除行数
	ChangedFiles int         `json:"changed_files"`          // 修改文件数
}

// Discussion 表示 GitHub Discussion
type Discussion struct {
	Title     string     `json:"title"`                 // Discussion 标题
	Number    int        `json:"number"`                // Discussion 编号
	State     string     `json:"state"`                 // 状态 (open/closed)
	Author    Author     `json:"author"`                // 作者
	Body      string     `json:"body"`                  // 正文内容
	CreatedAt time.Time  `json:"created_at"`            // 创建时间
	UpdatedAt time.Time  `json:"updated_at"`            // 更新时间
	Comments  []Comment  `json:"comments"`              // 回复列表
	Answer    *Comment   `json:"answer,omitempty"`      // 被标记为 Answer 的回复（可选）
	Category  string     `json:"category,omitempty"`    // 分类（可选）
}
