# Technical Implementation Plan - issue2md

**文档版本:** 1.0
**状态:** 待审批
**创建日期:** 2025-01-06
**基于 Spec:** [Spec 001: 核心功能](./spec.md)

---

## Table of Contents

1. [技术上下文](#技术上下文)
2. [合宪性审查](#合宪性审查)
3. [项目结构细化](#项目结构细化)
4. [核心数据结构](#核心数据结构)
5. [接口设计](#接口设计)
6. [实施路线图](#实施路线图)
7. [风险评估与缓解](#风险评估与缓解)

---

## 技术上下文

### 技术栈选型

本项目的核心技术栈严格遵循**简单性原则**和**标准库优先**原则：

| 技术领域 | 选型 | 理由 |
|---------|------|------|
| **编程语言** | Go (>= 1.21.0) | 简单、高性能、优秀的并发支持、标准库完善 |
| **Web 框架** | `net/http` (标准库) | 不引入 Gin/Echo 等外部框架，降低依赖复杂度 |
| **GitHub API 客户端** | `google/go-github` v60+ | GitHub 官方维护的 Go 库，稳定可靠 |
| **GraphQL 支持** | `google/go-github` 的 GraphQL 支持 | 统一库，避免引入多个依赖 |
| **Markdown 处理** | 标准库 `text/template` + `strings.Builder` | 不引入第三方 Markdown 库，保持简单 |
| **数据存储** | 无数据库（实时 API 获取） | 工具类应用，无需持久化 |
| **CLI 框架** | 标准库 `flag` | 满足需求，无需 Cobra |
| **测试框架** | 标准库 `testing` + `httptest` | 遵循宪法优先集成测试，不依赖 testify |
| **HTTP 客户端** | 标准库 `net/http` | 配合 go-github 使用 |

### 外部依赖

```go
// go.mod
module github.com/bigwhite/issue2md

go 1.21.0

require github.com/google/go-github v60.0.0+incompatible
```

**唯一外部依赖说明：**
- `google/go-github`: GitHub 官方客户端库，用于简化 API 调用
  - 包含完整的 REST API v3 支持
  - 包含 GraphQL API v4 支持
  - 自动处理认证、速率限制等底层细节

### 架构风格

- **分层架构**: CLI → Business Logic → Infrastructure
- **依赖方向**: 外层依赖内层，内层零依赖
- **通信方式**: 同步函数调用，无消息队列或事件总线
- **并发模型**: 单线程顺序执行（MVP），未来可扩展为并发处理批量 URL

---

## 合宪性审查

本技术方案严格遵循 `constitution.md` 的三条核心原则。以下为逐条审查：

### 第一条：简单性原则 (Simplicity First)

| 原则条款 | 技术方案体现 | 审查结果 |
|---------|-------------|---------|
| **1.1 (YAGNI)** | 只实现 Spec 明确要求的功能（Issue/PR/Discussion 转换）<br>不实现：缓存机制、批量处理、配置文件、插件系统 | ✅ 通过 |
| **1.2 (标准库优先)** | HTTP: `net/http`<br>JSON: `encoding/json`<br>模板: `text/template`<br>CLI: `flag`<br>唯一外部依赖：`google/go-github`（官方库，不可避免） | ✅ 通过 |
| **1.3 (反过度工程)** | - 不引入接口抽象（如 Repository 模式）<br>- 不使用依赖注入框架<br>- 简单的函数调用优于复杂的交互模式<br>- 数据结构扁平化，避免深层嵌套 | ✅ 通过 |

**特殊说明：**
使用 `google/go-github` 库虽然引入外部依赖，但它是 **GitHub 官方维护** 的库，且：
- 避免手动处理 HTTP 请求、认证、速率限制等复杂逻辑
- 提供类型安全的 API
- 与标准库 `net/http` 完美集成
- 符合"避免重复造轮子"的工程原则

因此，这不违反简单性原则。

---

### 第二条：测试先行铁律 (Test-First Imperative)

| 原则条款 | 技术方案体现 | 审查结果 |
|---------|-------------|---------|
| **2.1 (TDD循环)** | 每个包的开发流程：<br>1. 先编写失败的测试<br>2. 实现最小化代码使测试通过<br>3. 重构优化代码<br>所有包都遵循 Red-Green-Refactor | ✅ 通过 |
| **2.2 (表格驱动)** | 所有单元测试采用表格驱动风格：<br>`func TestParseURL(t *testing.T)`<br>`tests := []struct { name string; url string; want *ParsedURL; wantErr error }{...}`<br>参考 Go 官方最佳实践 | ✅ 通过 |
| **2.3 (拒绝Mocks)** | **集成测试优先策略**：<br>- 使用 `httptest.Server` 模拟 GitHub API<br>- 使用真实的 `go-github` 客户端进行测试<br>- 避免使用 `mock` 库（如 testify/mock）<br>- 测试真实的 HTTP 交互、错误处理、数据解析 | ✅ 通过 |

**测试策略详细说明：**

1. **单元测试**：测试纯逻辑部分（URL 解析、Markdown 格式化）
2. **集成测试**：测试与 GitHub API 的交互（使用 `httptest.Server`）
3. **端到端测试**：测试完整的 CLI 流程（使用真实的测试 Issue/PR）

示例：
```go
// 集成测试示例（不使用 Mock）
func TestClient_FetchIssue_Integration(t *testing.T) {
    // 使用 httptest.Server 模拟 GitHub API
    server := httptest.NewServer(http.HandlerFunc(githubAPIHandler))
    defer server.Close()

    client := NewClient("") // 创建真实客户端
    client.baseURL = server.URL

    issue, err := client.FetchIssue("owner", "repo", 123, false)

    // 断言真实的响应解析结果
    assertIssueEqual(t, issue, wantIssue)
}
```

---

### 第三条：明确性原则 (Clarity and Explicitness)

| 原则条款 | 技术方案体现 | 审查结果 |
|---------|-------------|---------|
| **3.1 (错误处理)** | **所有错误必须显式处理**：<br>- 使用 `fmt.Errorf("context: %w", err)` 包装错误<br>- 定义明确的错误类型（使用 `errors.New()` 和 `errors.Is()`）<br>- 错误信息清晰、可操作<br>- 在 CLI 层将错误转换为用户友好的消息 | ✅ 通过 |
| **3.2 (无全局变量)** | **依赖显式注入**：<br>- 配置通过 `Config` 结构体传递<br>- HTTP Client 通过 `NewClient(token string)` 注入<br>- 无 `var globalConfig` 或 `var globalClient`<br>- 所有依赖通过函数参数或结构体成员传递 | ✅ 通过 |

**错误处理示例：**

```go
// ✅ 正确：显式错误处理
func (c *Client) FetchIssue(owner, repo string, number int, includeReactions bool) (*Issue, error) {
    issue, _, err := c.client.Issues.Get(context.Background(), owner, repo, number)
    if err != nil {
        // 包装错误，保留上下文
        return nil, fmt.Errorf("failed to fetch issue %s/%s#%d: %w", owner, repo, number, err)
    }

    // ... 处理逻辑
    return parsedIssue, nil
}

// ❌ 错误：忽略错误（禁止）
func (c *Client) FetchIssue(...) (*Issue, error) {
    issue, _, err := c.client.Issues.Get(...)
    // 忽略错误（违反宪法）
    return parseIssue(issue), nil
}
```

**依赖注入示例：**

```go
// ✅ 正确：依赖显式注入
type Client struct {
    client *github.Client
    token  string
}

func NewClient(token string) *Client {
    // 显式注入依赖
    ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
    tc := oauth2.NewClient(context.Background(), ts)
    return &Client{
        client: github.NewClient(tc),
        token:  token,
    }
}

// ❌ 错误：使用全局变量（禁止）
var globalClient *github.Client

func init() {
    globalClient = github.NewClient(nil)
}
```

---

## 项目结构细化

### 完整目录树

```
issue2md/
├── cmd/
│   ├── issue2md/
│   │   └── main.go                 # CLI 入口点
│   └── issue2mdweb/
│       └── main.go                 # Web 服务入口点（未来）
│
├── internal/
│   ├── parser/
│   │   ├── parser.go               # URL 解析与类型识别
│   │   ├── parser_test.go          # 表格驱动测试
│   │   └── types.go                # URLType, ParsedURL 定义
│   │
│   ├── github/
│   │   ├── client.go               # GitHub API 客户端
│   │   ├── client_test.go          # 集成测试（httptest）
│   │   ├── issue.go                # Issue 数据获取
│   │   ├── pull.go                 # Pull Request 数据获取
│   │   ├── discussion.go           # Discussion 数据获取（GraphQL）
│   │   ├── types.go                # Issue, PullRequest, Discussion 等数据结构
│   │   └── errors.go               # 错误定义
│   │
│   ├── converter/
│   │   ├── converter.go            # 主转换器
│   │   ├── converter_test.go       # 单元测试
│   │   ├── issue.go                # Issue 转 Markdown
│   │   ├── pull.go                 # PR 转 Markdown
│   │   ├── discussion.go           # Discussion 转 Markdown
│   │   ├── frontmatter.go          # YAML Front Matter 生成
│   │   ├── formatter.go            # 辅助格式化函数
│   │   └── types.go                # Options, OutputFormat 定义
│   │
│   ├── cli/
│   │   ├── cli.go                  # CLI 主逻辑
│   │   ├── cli_test.go             # 测试
│   │   └── help.go                 # 帮助信息生成
│   │
│   └── config/
│       ├── config.go               # 配置结构定义
│       ├── config_test.go          # 测试
│       └── loader.go               # 命令行参数解析
│
├── web/
│   ├── templates/
│   │   └── index.html              # Web 界面模板（未来）
│   └── static/
│       └── style.css               # 样式文件（未来）
│
├── specs/
│   └── 001-core-functionality/
│       ├── spec.md                 # 需求规格
│       ├── api-sketch.md           # API 设计草稿
│       └── plan.md                 # 本文档
│
├── Makefile                        # 构建脚本
├── README.md                       # 项目文档
├── go.mod                          # Go 模块定义
├── go.sum                          # 依赖锁定
├── CLAUDE.md                       # AI 协作指令
└── constitution.md                 # 项目开发宪法
```

### 包职责说明

#### 1. `internal/parser` 包

**职责**: URL 解析与 GitHub 资源类型识别

**对外暴露**:
- `func ParseURL(rawURL string) (*ParsedURL, error)`
- `type URLType`
- `type ParsedURL`

**依赖**: 零依赖（仅使用标准库 `net/url`, `regexp`）

**特点**:
- 纯函数，无状态
- 易于单元测试
- 无副作用

#### 2. `internal/github` 包

**职责**: GitHub API 交互（REST + GraphQL）

**对外暴露**:
- `func NewClient(token string) *Client`
- `func (c *Client) FetchIssue(...) (*github.Issue, error)`
- `func (c *Client) FetchPullRequest(...) (*github.PullRequest, error)`
- `func (c *Client) FetchDiscussion(...) (*github.Discussion, error)`
- 自定义数据结构（见下一节）

**依赖**:
- `github.com/google/go-github`（必须）
- 标准库 `context`, `fmt`, `time`

**特点**:
- 封装 `go-github` 客户端
- 统一错误处理
- 支持 REST 和 GraphQL 混合使用

#### 3. `internal/converter` 包

**职责**: 将 GitHub 数据转换为 Markdown

**对外暴露**:
- `func ConvertIssue(issue *github.Issue, opts *Options) ([]byte, error)`
- `func ConvertPullRequest(pr *github.PullRequest, opts *Options) ([]byte, error)`
- `func ConvertDiscussion(discussion *github.Discussion, opts *Options) ([]byte, error)`
- `type Options`

**依赖**:
- `internal/github`（仅引用数据结构）
- 标准库 `text/template`, `bytes.Buffer`, `strings`

**特点**:
- 纯函数，无副作用
- 易于单元测试
- 支持模板化输出

#### 4. `internal/config` 包

**职责**: 配置管理（命令行参数 + 环境变量）

**对外暴露**:
- `func LoadConfig(args []string) (*Config, error)`
- `func (c *Config) Validate() error`
- `type Config`

**依赖**: 零依赖（仅使用标准库 `flag`, `os`）

**特点**:
- 从 `os.Args` 解析参数
- 从环境变量读取 `GITHUB_TOKEN`
- 配置验证

#### 5. `internal/cli` 包

**职责**: CLI 业务逻辑编排

**对外暴露**:
- `func Run() int`

**依赖**:
- `internal/config`
- `internal/parser`
- `internal/github`
- `internal/converter`

**特点**:
- 组合所有包
- 实现主流程
- 用户友好的错误输出

### 包依赖关系图

```
┌─────────────────────────────────────────┐
│          cmd/issue2md/main.go           │
│         (CLI Entry Point)                │
└──────────────┬──────────────────────────┘
               │
               ▼
┌─────────────────────────────────────────┐
│           internal/cli                  │
│       (Orchestration Layer)              │
└───┬────────┬────────┬────────┬──────────┘
    │        │        │        │
    ▼        ▼        ▼        ▼
┌────┐  ┌──────┐  ┌─────┐  ┌──────────┐
│conf│  │parser│  │github│  │converter│
│ig  │  │      │  │      │  │          │
└────┘  └──────┘  └──┬──┘  └─────┬────┘
                    │           │
                    │           │
                    ▼           ▼
            ┌─────────────────────────┐
            │  google/go-github       │
            │  (External Dependency)  │
            └─────────────────────────┘
```

**依赖规则**:
1. `cmd` 可以依赖所有 `internal` 包
2. `internal/cli` 可以依赖其他 `internal` 包
3. `internal/github` 和 `internal/converter` 都不依赖其他 `internal` 包
4. `internal/parser` 和 `internal/config` 零依赖

---

## 核心数据结构

本节定义在模块间流转的核心 Go 结构体。

### URL 解析相关（`internal/parser`）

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
```

---

### GitHub 数据模型（`internal/github`）

为了减少与 `go-github` 的耦合，我们定义自己的数据结构：

```go
// Author 表示 GitHub 用户
type Author struct {
    Login     string    `json:"login"`
    HTMLURL   string    `json:"html_url"`
    Type      string    `json:"type"`      // "User" or "Bot"
    CreatedAt time.Time `json:"created_at"`
}

// Reaction 表示 Reactions 统计
type Reaction struct {
    TotalCount int `json:"total_count"`
    PlusOne    int `json:"+1"`           // 👍
    MinusOne   int `json:"-1"`           // 👎
    Laugh      int `json:"laugh"`        // 😄
    Hooray     int `json:"hooray"`       // 🎉
    Confused   int `json:"confused"`     // 😲
    Heart      int `json:"heart"`        // ❤️
    Rocket     int `json:"rocket"`       // 🚀
    Eyes       int `json:"eyes"`         // 👀
}

// Comment 表示通用评论（适用于 Issue/PR/Discussion）
type Comment struct {
    Author    Author     `json:"author"`
    Body      string     `json:"body"`
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
    Reactions *Reaction  `json:"reactions,omitempty"` // 可选
    IsAnswer  bool       `json:"is_answer,omitempty"` // 仅 Discussion
}

// Issue 表示 GitHub Issue
type Issue struct {
    Title      string     `json:"title"`
    Number     int        `json:"number"`
    State      string     `json:"state"` // "open" | "closed"
    Author     Author     `json:"author"`
    Body       string     `json:"body"`
    CreatedAt  time.Time  `json:"created_at"`
    UpdatedAt  time.Time  `json:"updated_at"`
    Comments   []Comment  `json:"comments"`
    Reactions  *Reaction  `json:"reactions,omitempty"` // 可选
    Labels     []string   `json:"labels"`
    Milestone  *string    `json:"milestone,omitempty"`
}

// PullRequest 表示 GitHub Pull Request
type PullRequest struct {
    Title      string     `json:"title"`
    Number     int        `json:"number"`
    State      string     `json:"state"` // "open" | "closed" | "merged"
    Author     Author     `json:"author"`
    Body       string     `json:"body"`
    CreatedAt  time.Time  `json:"created_at"`
    UpdatedAt  time.Time  `json:"updated_at"`
    MergedAt   *time.Time `json:"merged_at,omitempty"`
    MergedBy   *Author    `json:"merged_by,omitempty"`
    Comments   []Comment  `json:"comments"` // 包含 General + Review Comments
    Reactions  *Reaction  `json:"reactions,omitempty"`
    Additions  int        `json:"additions"`  // 变更行数（可选）
    Deletions  int        `json:"deletions"`  // 变更行数（可选）
    ChangedFiles int       `json:"changed_files"` // 变更文件数（可选）
}

// Discussion 表示 GitHub Discussion
type Discussion struct {
    Title      string     `json:"title"`
    Number     int        `json:"number"`
    State      string     `json:"state"` // "open" | "closed"
    Author     Author     `json:"author"`
    Body       string     `json:"body"`
    CreatedAt  time.Time  `json:"created_at"`
    UpdatedAt  time.Time  `json:"updated_at"`
    Comments   []Comment  `json:"comments"` // 在 Discussion 中称为 "replies"
    Answer     *Comment   `json:"answer,omitempty"` // 被标记为 Answer 的回复
    Category   string     `json:"category,omitempty"` // Discussion 分类
}
```

**设计决策说明**:
1. **不直接使用 `go-github` 的类型**：避免耦合，便于未来扩展
2. **统一 `Comment` 类型**：Issue、PR、Comment 的评论结构类似，统一复用
3. **时间使用 `time.Time`**：便于格式化和计算
4. **可选字段使用指针**：`*Reaction`, `*string` 等表示可选

---

### 配置模型（`internal/config`）

```go
// Config 表示应用配置
type Config struct {
    // GitHub 配置
    GitHubToken string // 从环境变量 GITHUB_TOKEN 读取

    // 转换选项
    EnableReactions bool // 是否包含 Reactions
    EnableUserLinks bool // 是否将用户名渲染为链接

    // 输出配置
    OutputFile string // 空字符串表示 stdout
    URL        string // 输入的 GitHub URL

    // 版本信息（构建时注入）
    Version   string
    BuildTime string
    CommitSHA string
}
```

---

### 转换器选项（`internal/converter`）

```go
// Options 转换选项
type Options struct {
    EnableReactions    bool  // 是否包含 Reactions 信息
    EnableUserLinks    bool  // 是否将用户名渲染为链接
    IncludeYAMLFront   bool  // 是否包含 YAML Front Matter (默认 true)
    DateFormat         string // 时间格式 (默认 "2006-01-02 15:04:05 UTC")
}
```

---

## 接口设计

### 1. `internal/parser` 包

```go
package parser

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
func ParseURL(rawURL string) (*ParsedURL, error)

// 错误定义
var (
    ErrInvalidURLFormat   = errors.New("invalid URL format")
    ErrUnsupportedURLType = errors.New("unsupported URL type")
)
```

**测试用例**（表格驱动）:
```go
func TestParseURL(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        want    *ParsedURL
        wantErr error
    }{
        {
            name: "valid issue URL",
            url:  "https://github.com/owner/repo/issues/123",
            want: &ParsedURL{
                Type:   TypeIssue,
                Owner:  "owner",
                Repo:   "repo",
                Number: 123,
            },
            wantErr: nil,
        },
        {
            name:    "invalid URL",
            url:     "not-a-url",
            want:    nil,
            wantErr: ErrInvalidURLFormat,
        },
        // ... 更多测试用例
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseURL(tt.url)
            if err != tt.wantErr {
                t.Errorf("ParseURL() error = %v, wantErr %v", err, tt.wantErr)
            }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("ParseURL() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

---

### 2. `internal/github` 包

```go
package github

// NewClient 创建新的 GitHub API 客户端
//
// 参数:
//   - token: GitHub Personal Access Token (可选，空字符串表示无认证)
//
// 返回:
//   - *Client: GitHub 客户端实例
func NewClient(token string) *Client

// Client 表示 GitHub API 客户端
type Client struct {
    client *github.Client // go-github 客户端
    token  string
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
func (c *Client) FetchIssue(owner, repo string, number int, includeReactions bool) (*Issue, error)

// FetchPullRequest 获取指定 PR 的完整信息
//
// 注意: 不包含代码 diff 和提交历史，只包含描述和评论
func (c *Client) FetchPullRequest(owner, repo string, number int, includeReactions bool) (*PullRequest, error)

// FetchDiscussion 获取指定 Discussion 的完整信息
//
// 使用 GraphQL API 获取数据
func (c *Client) FetchDiscussion(owner, repo string, number int, includeReactions bool) (*Discussion, error)

// 错误定义
var (
    ErrNotFound          = errors.New("resource not found")
    ErrAccessDenied      = errors.New("access denied")
    ErrRateLimitExceeded = errors.New("API rate limit exceeded")
)
```

**实现关键点**:

1. **Issue/PR** (REST API):
```go
func (c *Client) FetchIssue(owner, repo string, number int, includeReactions bool) (*Issue, error) {
    // 1. 获取 Issue 主数据
    issue, resp, err := c.client.Issues.Get(context.Background(), owner, repo, number)
    if err != nil {
        if resp.StatusCode == 404 {
            return nil, fmt.Errorf("issue not found: %w", ErrNotFound)
        }
        return nil, fmt.Errorf("failed to fetch issue: %w", err)
    }

    // 2. 获取评论
    comments, _, err := c.client.Issues.ListComments(context.Background(), owner, repo, number, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch comments: %w", err)
    }

    // 3. 转换为内部数据结构
    parsedIssue := parseGitHubIssue(issue, comments, includeReactions)
    return parsedIssue, nil
}
```

2. **Discussion** (GraphQL API):
```go
func (c *Client) FetchDiscussion(owner, repo string, number int, includeReactions bool) (*Discussion, error) {
    // 使用 GraphQL 查询
    query := `
    query($owner: String!, $repo: String!, $number: Int!) {
        repository(owner: $owner, name: $repo) {
            discussion(number: $number) {
                title
                body
                state
                author { login }
                comments(first: 100) {
                    nodes {
                        body
                        author { login }
                        createdAt
                        isAnswer
                    }
                }
            }
        }
    }`

    // 执行查询并解析结果
    // ...
}
```

---

### 3. `internal/converter` 包

```go
package converter

// ConvertIssue 将 Issue 转换为 Markdown
//
// 参数:
//   - issue: Issue 数据
//   - opts: 转换选项
//
// 返回:
//   - []byte: Markdown 字节流
//   - error: 转换错误
func ConvertIssue(issue *github.Issue, opts *Options) ([]byte, error)

// ConvertPullRequest 将 Pull Request 转换为 Markdown
func ConvertPullRequest(pr *github.PullRequest, opts *Options) ([]byte, error)

// ConvertDiscussion 将 Discussion 转换为 Markdown
func ConvertDiscussion(discussion *github.Discussion, opts *Options) ([]byte, error)

// 内部辅助函数（不导出）

// generateYAMLFrontMatter 生成 YAML front matter
func generateYAMLFrontMatter(data interface{}) ([]byte, error)

// formatAuthor 格式化作者信息
func formatAuthor(author github.Author, enableLinks bool) string

// formatReactions 格式化 Reactions 信息
func formatReactions(reactions github.Reaction) string

// formatComment 格式化单条评论
func formatComment(comment github.Comment, opts *Options) []byte
```

**Markdown 生成逻辑**:

```go
func ConvertIssue(issue *github.Issue, opts *Options) ([]byte, error) {
    var buf bytes.Buffer

    // 1. 生成 YAML Front Matter
    if opts.IncludeYAMLFront {
        fm := map[string]interface{}{
            "title":      issue.Title,
            "url":        fmt.Sprintf("https://github.com/.../%d", issue.Number),
            "author":     issue.Author.Login,
            "created_at": issue.CreatedAt.Format(time.RFC3339),
            "status":     issue.State,
            "type":       "issue",
        }
        yaml, err := generateYAMLFrontMatter(fm)
        if err != nil {
            return nil, fmt.Errorf("failed to generate front matter: %w", err)
        }
        buf.Write(yaml)
        buf.WriteByte('\n')
    }

    // 2. 生成标题
    fmt.Fprintf(&buf, "# %s - #%d\n\n", issue.Title, issue.Number)
    fmt.Fprintf(&buf, "**Status:** %s | **Author:** %s | **Created:** %s\n\n",
        issue.State,
        formatAuthor(issue.Author, opts.EnableUserLinks),
        issue.CreatedAt.Format("2006-01-02 15:04:05 UTC"))

    // 3. 生成正文
    buf.WriteString("## Description\n\n")
    buf.WriteString(issue.Body)
    buf.WriteString("\n\n")

    // 4. 生成评论
    buf.WriteString("## Comments\n\n")
    for _, comment := range issue.Comments {
        buf.Write(formatComment(comment, opts))
        buf.WriteString("\n")
    }

    return buf.Bytes(), nil
}
```

---

### 4. `internal/config` 包

```go
package config

// LoadConfig 从命令行参数和环境变量加载配置
//
// 参数:
//   - args: 命令行参数（通常为 os.Args[1:]）
//
// 返回:
//   - *Config: 配置对象
//   - error: 配置错误（参数解析失败等）
func LoadConfig(args []string) (*Config, error)

// Validate 验证配置的有效性
//
// 返回:
//   - error: 如果配置无效
func (c *Config) Validate() error
```

**实现示例**:

```go
func LoadConfig(args []string) (*Config, error) {
    cfg := &Config{
        // 从环境变量读取 Token
        GitHubToken: os.Getenv("GITHUB_TOKEN"),

        // 版本信息（构建时注入）
        Version:   version,
        BuildTime: buildTime,
        CommitSHA: commitSHA,
    }

    // 定义命令行 Flag
    flags := flag.NewFlagSet("issue2md", flag.ContinueOnError)
    flags.BoolVar(&cfg.EnableReactions, "enable-reactions", false, "Include reactions")
    flags.BoolVar(&cfg.EnableUserLinks, "enable-user-links", false, "Enable user links")

    // 解析参数
    if err := flags.Parse(args); err != nil {
        return nil, fmt.Errorf("failed to parse flags: %w", err)
    }

    // 获取位置参数
    positional := flags.Args()
    if len(positional) < 1 {
        return nil, errors.New("missing required argument: <url>")
    }
    cfg.URL = positional[0]

    if len(positional) > 1 {
        cfg.OutputFile = positional[1]
    }

    // 验证配置
    if err := cfg.Validate(); err != nil {
        return nil, err
    }

    return cfg, nil
}
```

---

### 5. `internal/cli` 包

```go
package cli

// Run 执行 CLI 主逻辑
//
// 返回:
//   - int: 退出码（0 表示成功，1 表示失败）
func Run() int

// Execute 执行转换并输出
//
// 参数:
//   - cfg: 配置对象
//
// 返回:
//   - error: 执行错误
func Execute(cfg *config.Config) error
```

**主流程实现**:

```go
func Run() int {
    // 1. 加载配置
    cfg, err := config.LoadConfig(os.Args[1:])
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        return 1
    }

    // 2. 解析 URL
    parsedURL, err := parser.ParseURL(cfg.URL)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        return 1
    }

    // 3. 创建 GitHub 客户端
    client := github.NewClient(cfg.GitHubToken)

    // 4. 获取数据
    var data interface{}
    var convErr error

    opts := &converter.Options{
        EnableReactions: cfg.EnableReactions,
        EnableUserLinks: cfg.EnableUserLinks,
        IncludeYAMLFront: true,
    }

    switch parsedURL.Type {
    case parser.TypeIssue:
        data, convErr = client.FetchIssue(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
    case parser.TypePull:
        data, convErr = client.FetchPullRequest(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
    case parser.TypeDiscussion:
        data, convErr = client.FetchDiscussion(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
    default:
        fmt.Fprintf(os.Stderr, "Error: unsupported URL type: %s\n", parsedURL.Type)
        return 1
    }

    if convErr != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", convErr)
        return 1
    }

    // 5. 转换为 Markdown
    var markdown []byte
    switch v := data.(type) {
    case *github.Issue:
        markdown, err = converter.ConvertIssue(v, opts)
    case *github.PullRequest:
        markdown, err = converter.ConvertPullRequest(v, opts)
    case *github.Discussion:
        markdown, err = converter.ConvertDiscussion(v, opts)
    }

    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: failed to convert: %v\n", err)
        return 1
    }

    // 6. 输出
    if cfg.OutputFile != "" {
        if err := os.WriteFile(cfg.OutputFile, markdown, 0644); err != nil {
            fmt.Fprintf(os.Stderr, "Error: failed to write file: %v\n", err)
            return 1
        }
    } else {
        os.Stdout.Write(markdown)
    }

    return 0
}
```

---

## 实施路线图

### Phase 1: URL 解析模块（1-2天）

**目标**: 实现 `internal/parser` 包

**任务**:
1. ✅ 定义 `URLType`, `ParsedURL` 数据结构
2. ✅ 实现 `ParseURL()` 函数
3. ✅ 编写表格驱动测试（覆盖正常/异常情况）
4. ✅ 测试通过

**验收标准**:
- [ ] 能正确解析 Issue/PR/Discussion URL
- [ ] 对无效 URL 返回明确的错误
- [ ] 测试覆盖率 > 90%

---

### Phase 2: GitHub API 客户端（2-3天）

**目标**: 实现 `internal/github` 包

**任务**:
1. ✅ 定义数据结构（`Issue`, `PullRequest`, `Discussion`, `Comment`, `Author`, `Reaction`）
2. ✅ 实现 `NewClient()` 构造函数
3. ✅ 实现 `FetchIssue()` (REST API)
4. ✅ 实现 `FetchPullRequest()` (REST API)
5. ✅ 实现 `FetchDiscussion()` (GraphQL API)
6. ✅ 编写集成测试（使用 `httptest.Server`）
7. ✅ 错误处理和速率限制处理

**验收标准**:
- [ ] 能正确获取 Issue/PR 数据
- [ ] Discussion 使用 GraphQL API
- [ ] 速率限制错误正确传递
- [ ] 集成测试覆盖主要场景

---

### Phase 3: Markdown 生成器（2-3天）

**目标**: 实现 `internal/converter` 包

**任务**:
1. ✅ 实现 `generateYAMLFrontMatter()`
2. ✅ 实现 `ConvertIssue()`
3. ✅ 实现 `ConvertPullRequest()`
4. ✅ 实现 `ConvertDiscussion()`
5. ✅ 实现辅助格式化函数（`formatAuthor`, `formatReactions`, `formatComment`）
6. ✅ 编写单元测试

**验收标准**:
- [ ] 输出符合 Spec 定义的格式
- [ ] YAML Front Matter 格式正确
- [ ] Reactions 和用户链接可选功能正常
- [ ] Discussion Answer 标记正确

---

### Phase 4: CLI 集成（1-2天）

**目标**: 实现 `internal/cli` 和 `internal/config` 包

**任务**:
1. ✅ 实现 `config.LoadConfig()`
2. ✅ 实现 `config.Validate()`
3. ✅ 实现 `cli.Run()` 主流程
4. ✅ 实现帮助信息生成
5. ✅ 实现版本信息
6. ✅ 集成所有模块

**验收标准**:
- [ ] 命令行参数解析正确
- [ ] 环境变量 `GITHUB_TOKEN` 正确读取
- [ ] 输出到文件和 stdout 都正常
- [ ] 错误信息清晰友好

---

### Phase 5: 测试与文档（1-2天）

**目标**: 完善测试和文档

**任务**:
1. ✅ 编写端到端测试（使用真实的测试 Issue）
2. ✅ 编写 README.md
3. ✅ 编写 Makefile
4. ✅ 代码审查和重构
5. ✅ 性能测试（确保 < 5秒）

**验收标准**:
- [ ] 端到端测试通过
- [ ] README 包含使用示例
- [ ] `make test` 全部通过
- [ ] `make build` 成功构建

---

### 总计: 7-12 天

---

## 风险评估与缓解

### 技术风险

| 风险 | 影响 | 概率 | 缓解措施 |
|------|------|------|---------|
| **GraphQL API 复杂度** | Discussion 使用 GraphQL，可能比 REST 复杂 | 中 | 提前研究 GraphQL 查询语法<br>使用 `go-github` 的 GraphQL 支持<br>编写专门的集成测试 |
| **go-github API 变更** | 外部库 API 不稳定 | 低 | 锁定版本号（go.sum）<br>封装内部数据结构，降低耦合 |
| **速率限制** | 无 Token 时仅有 60 次/小时 | 中 | 在文档中明确说明<br>提示用户设置 Token<br>错误信息友好 |
| **Markdown 格式兼容性** | 不同工具对 GFM 支持不一致 | 低 | 遵循 GitHub 官方规范<br>保留原始格式不过度处理 |

### 工程风险

| 风险 | 影响 | 概率 | 缓解措施 |
|------|------|------|---------|
| **测试覆盖率不足** | 集成测试难以覆盖所有场景 | 中 | 优先使用 `httptest.Server`<br>编写真实的端到端测试<br>手动测试验证 |
| **性能不达标** | API 请求耗时过长 | 低 | 使用并发获取评论（如果性能瓶颈）<br>设置合理的超时时间 |
| **依赖冲突** | `go-github` 依赖过多 | 低 | 仅使用必要的功能<br>定期更新依赖 |

### 业务风险

| 风险 | 影响 | 概率 | 缓解措施 |
|------|------|------|---------|
| **GitHub API 政策变更** | API 限制或收费 | 低 | 关注 GitHub 公告<br>遵循 API 最佳实践<br>文档中说明限制 |
| **用户隐私泄露** | Token 在 Shell 历史中泄露 | 低 | 不提供 `--token` 参数<br>仅通过环境变量读取<br>文档中明确提示 |

---

## 附录

### A. Makefile 模板

```makefile
.PHONY: build test clean run

# 构建变量
BINARY_NAME=issue2md
VERSION=$(shell git describe --tags --always)
BUILD_TIME=$(shell date +%Y-%m-%dT%H:%M:%S%z)
COMMIT_SHA=$(shell git rev-parse --short HEAD)

# 构建标签
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.commitSHA=$(COMMIT_SHA)"

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) cmd/issue2md/main.go

test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

run:
	go run cmd/issue2md/main.go

install:
	go install $(LDFLAGS) cmd/issue2md/main.go
```

### B. 测试数据准备

用于端到端测试的真实 GitHub Issue/PR/Discussion:

- **Issue**: `https://github.com/bigwhite/issue2md/issues/1` (示例)
- **PR**: `https://github.com/bigwhite/issue2md/pull/2` (示例)
- **Discussion**: `https://github.com/bigwhite/issue2md/discussions/3` (示例)

---

**文档结束**

**下一步**: 开始 Phase 1 - URL 解析模块的 TDD 开发
