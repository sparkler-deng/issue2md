# API Sketch - 包接口设计草稿

**版本:** 1.0
**创建日期:** 2025-01-06
**状态:** 设计草稿，待实施

---

## 设计原则

根据 `constitution.md` 的核心原则：

1. **简单性优先**：不过度抽象，接口简洁明了
2. **标准库优先**：使用 Go 标准库，避免不必要的外部依赖
3. **显式错误处理**：所有错误必须显式返回并包装
4. **包内聚**：每个包职责单一，边界清晰

---

## 1. `internal/parser` 包

**职责：** URL 解析与类型识别

### 类型定义

```go
// URLType 表示 GitHub 资源类型
type URLType int

const (
    TypeUnknown URLType = iota
    TypeIssue
    TypePull
    TypeDiscussion
)

// String 返回类型的字符串表示
func (t URLType) String() string

// ParsedURL 表示解析后的 URL 信息
type ParsedURL struct {
    Type     URLType
    Owner    string
    Repo     string
    Number   int
    Original string // 原始 URL
}
```

### 公开接口

```go
// ParseURL 解析 GitHub URL 并识别类型
// 支持格式：
//   - https://github.com/owner/repo/issues/123
//   - https://github.com/owner/repo/pull/456
//   - https://github.com/owner/repo/discussions/789
//
// 返回错误：
//   - ErrInvalidURLFormat: URL 格式无效
//   - ErrUnsupportedURLType: 不支持的 URL 类型
func ParseURL(rawURL string) (*ParsedURL, error)

// ErrInvalidURLFormat 表示 URL 格式无效
var ErrInvalidURLFormat = errors.New("invalid URL format")

// ErrUnsupportedURLType 表示不支持的 URL 类型
var ErrUnsupportedURLType = errors.New("unsupported URL type")
```

---

## 2. `internal/github` 包

**职责：** GitHub API 交互

### 数据结构

```go
// Author 表示作者信息
type Author struct {
    Login     string // 用户名
    HTMLURL   string // GitHub 主页 URL
    Type      string // 用户类型 (User/Bot)
    CreatedAt time.Time
}

// Reaction 表示 Reactions 信息
type Reaction struct {
    TotalCount int
    PlusOne    int // 👍
    MinusOne   int // 👎
    Laugh      int // 😄
    Hooray     int // 🎉
    Confused   int // 😲
    Heart      int // ❤️
    Rocket     int // 🚀
    Eyes       int // 👀
}

// Comment 表示通用评论
type Comment struct {
    Author      Author
    Body        string
    CreatedAt   time.Time
    UpdatedAt   time.Time
    Reactions   *Reaction // 可选
    IsAnswer    bool      // 仅 Discussion 使用
}

// Issue 表示 GitHub Issue
type Issue struct {
    Title      string
    Number     int
    State      string // "open" | "closed"
    Author     Author
    Body       string
    CreatedAt  time.Time
    UpdatedAt  time.Time
    Comments   []Comment
    Reactions  *Reaction // 可选
    Labels     []string
    Milestone  *string
}

// PullRequest 表示 GitHub Pull Request
type PullRequest struct {
    Title      string
    Number     int
    State      string // "open" | "closed" | "merged"
    Author     Author
    Body       string
    CreatedAt  time.Time
    UpdatedAt  time.Time
    MergedAt   *time.Time
    Comments   []Comment // 包含 General 和 Review Comments
    Reactions  *Reaction // 可选
}

// Discussion 表示 GitHub Discussion
type Discussion struct {
    Title      string
    Number     int
    State      string // "open" | "closed"
    Author     Author
    Body       string
    CreatedAt  time.Time
    UpdatedAt  time.Time
    Comments   []Comment // 在 Discussion 中称为 "replies"
    Answer     *Comment  // 被标记为 Answer 的回复
}
```

### 公开接口

```go
// Client 表示 GitHub API 客户端
type Client struct {
    token      string // GitHub Personal Access Token (可选)
    httpClient *http.Client
    baseURL    string
}

// NewClient 创建新的 GitHub API 客户端
// token 为可选参数，如果为空则进行匿名访问（受速率限制）
func NewClient(token string) *Client

// FetchIssue 获取指定 Issue 的完整信息
// owner: 仓库所有者
// repo: 仓库名称
// number: Issue 编号
// includeReactions: 是否包含 Reactions 信息
//
// 返回错误：
//   - ErrNotFound: 资源不存在
//   - ErrAccessDenied: 无权访问
//   - ErrRateLimitExceeded: 超出速率限制
//   - 网络错误等
func (c *Client) FetchIssue(owner, repo string, number int, includeReactions bool) (*Issue, error)

// FetchPullRequest 获取指定 PR 的完整信息
// 注意：不包含代码 diff 和提交历史
func (c *Client) FetchPullRequest(owner, repo string, number int, includeReactions bool) (*PullRequest, error)

// FetchDiscussion 获取指定 Discussion 的完整信息
func (c *Client) FetchDiscussion(owner, repo string, number int, includeReactions bool) (*Discussion, error)

// 错误定义
var (
    ErrNotFound          = errors.New("resource not found")
    ErrAccessDenied      = errors.New("access denied")
    ErrRateLimitExceeded = errors.New("API rate limit exceeded")
)
```

### 实现细节（内部）

```go
// 内部辅助方法（不导出）

func (c *Client) doRequest(path string) (*http.Response, error)
func (c *Client) parseRateLimit(resp *http.Response) error
func (c *Client) get(endpoint string, v interface{}) error
```

---

## 3. `internal/converter` 包

**职责：** 将 GitHub 数据转换为 Markdown

### 配置选项

```go
// Options 转换选项
type Options struct {
    EnableReactions    bool // 是否包含 Reactions
    EnableUserLinks    bool // 是否将用户名渲染为链接
    IncludeYAMLFront   bool // 是否包含 YAML Front Matter (默认 true)
}
```

### 公开接口

```go
// ConvertIssue 将 Issue 转换为 Markdown
func ConvertIssue(issue *github.Issue, opts *Options) ([]byte, error)

// ConvertPullRequest 将 Pull Request 转换为 Markdown
func ConvertPullRequest(pr *github.PullRequest, opts *Options) ([]byte, error)

// ConvertDiscussion 将 Discussion 转换为 Markdown
func ConvertDiscussion(discussion *github.Discussion, opts *Options) ([]byte, error)
```

### 实现细节（内部）

```go
// 内部辅助方法（不导出）

// generateYAMLFrontMatter 生成 YAML front matter
func generateYAMLFrontMatter(data interface{}) ([]byte, error)

// formatAuthor 格式化作者信息
func formatAuthor(author github.Author, enableLinks bool) string

// formatReactions 格式化 Reactions 信息
func formatReactions(reactions github.Reaction) string

// formatComment 格式化单条评论
func formatComment(comment github.Comment, enableLinks bool) []byte
```

---

## 4. `internal/config` 包

**职责：** 配置管理

### 配置结构

```go
// Config 表示应用配置
type Config struct {
    // GitHub Token (从环境变量 GITHUB_TOKEN 读取)
    GitHubToken string

    // 转换选项
    EnableReactions bool
    EnableUserLinks bool

    // 输出配置
    OutputFile string // 空字符串表示输出到 stdout
}

// LoadConfig 从环境变量和命令行参数加载配置
func LoadConfig(args []string) (*Config, error)

// Validate 验证配置的有效性
func (c *Config) Validate() error
```

---

## 5. `internal/cli` 包

**职责：** 命令行接口逻辑

### 公开接口

```go
// Run 执行 CLI 主逻辑
// 返回 exit code
func Run() int

// Execute 执行转换并输出
func Execute(cfg *config.Config, url string) error
```

### 内部流程

```go
// 内部执行流程（不导出）

func executeConversion(cfg *config.Config, parsedURL *parser.ParsedURL) error
func writeOutput(data []byte, output string) error
```

---

## 6. `cmd/issue2md` 包

**职责：** CLI 入口点

### 主函数

```go
func main() {
    os.Exit(cli.Run())
}
```

---

## 7. `cmd/issue2mdweb` 包

**职责：** Web 服务入口点（未来功能）

### 主函数

```go
func main() {
    // TODO: 实现启动 HTTP 服务
}
```

---

## 包依赖关系

```
cmd/issue2md
    └── internal/cli
            ├── internal/config
            ├── internal/parser
            ├── internal/github
            └── internal/converter
                    └── internal/github (仅数据结构)
```

**依赖规则：**
- `github` 包：**零依赖**（仅使用标准库）
- `parser` 包：**零依赖**
- `converter` 包：依赖 `github` 包（仅数据结构）
- `config` 包：依赖标准库
- `cli` 包：组合以上所有包

---

## 数据流示例

```go
// CLI 执行流程示例

func main() {
    // 1. 加载配置
    cfg := config.LoadConfig(os.Args[1:])

    // 2. 解析 URL
    parsedURL, err := parser.ParseURL(cfg.URL)
    if err != nil {
        log.Fatalf("Error: %w", err)
    }

    // 3. 创建 GitHub 客户端
    client := github.NewClient(cfg.GitHubToken)

    // 4. 获取数据
    var data interface{}
    switch parsedURL.Type {
    case parser.TypeIssue:
        data, err = client.FetchIssue(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
    case parser.TypePull:
        data, err = client.FetchPullRequest(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
    case parser.TypeDiscussion:
        data, err = client.FetchDiscussion(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
    }

    // 5. 转换为 Markdown
    opts := &converter.Options{
        EnableReactions: cfg.EnableReactions,
        EnableUserLinks: cfg.EnableUserLinks,
    }

    var markdown []byte
    switch v := data.(type) {
    case *github.Issue:
        markdown, err = converter.ConvertIssue(v, opts)
    case *github.PullRequest:
        markdown, err = converter.ConvertPullRequest(v, opts)
    case *github.Discussion:
        markdown, err = converter.ConvertDiscussion(v, opts)
    }

    // 6. 输出
    if cfg.OutputFile != "" {
        os.WriteFile(cfg.OutputFile, markdown, 0644)
    } else {
        os.Stdout.Write(markdown)
    }
}
```

---

## 测试策略

### 单元测试

每个包都应包含表格驱动测试：

```go
// 示例：internal/parser/parser_test.go

func TestParseURL(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        want    *parser.ParsedURL
        wantErr error
    }{
        {
            name: "valid issue URL",
            url:  "https://github.com/owner/repo/issues/123",
            want: &parser.ParsedURL{
                Type:   parser.TypeIssue,
                Owner:  "owner",
                Repo:   "repo",
                Number: 123,
            },
        },
        // ... 更多测试用例
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := parser.ParseURL(tt.url)
            if err != tt.wantErr {
                t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
            }
            // ... 更多断言
        })
    }
}
```

### 集成测试

```go
// 示例：使用 httptest.Server 模拟 GitHub API

func TestClient_FetchIssue(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 返回模拟数据
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{...}`))
    }))
    defer server.Close()

    client := NewClient("")
    client.baseURL = server.URL

    issue, err := client.FetchIssue("owner", "repo", 123, false)
    // ... 断言
}
```

---

## 待讨论的问题

1. **GitHub Discussion API**: REST API 对 Discussion 支持有限，可能需要使用 GraphQL API。是否接受引入 GraphQL 客户端依赖？

2. **错误信息国际化**: 当前设计错误信息为英文，是否考虑支持多语言？

3. **并发控制**: 如果未来支持批量处理，是否需要添加并发控制和速率限制？

4. **缓存机制**: 是否考虑添加本地缓存以避免重复请求？

---

## 变更历史

| 版本 | 日期 | 变更内容 | 作者 |
|------|------|---------|------|
| 1.0 | 2025-01-06 | 初始设计 | Claude |
