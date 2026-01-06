# Implementation Tasks List - issue2md

**文档版本:** 1.0
**创建日期:** 2025-01-06
**基于文档:** [Spec 001](./spec.md) | [Plan 001](./plan.md)

---

## 任务列表说明

### 符号约定
- **[P]**: 可并行任务 (Parallel - 无依赖关系，可同时执行)
- **依赖**: 任务的执行顺序依赖
- **测试先行**: 每个功能实现前必须先编写测试（TDD）

### 任务粒度原则
- 每个任务只涉及**一个主要文件**的创建或修改
- 任务应该是**原子化**的，可以在 30-60 分钟内完成
- 测试任务必须在实现任务之前

### 完成标准
- **测试任务**: 测试代码编写完成，运行时**失败** (Red 状态)
- **实现任务**: 对应测试**通过** (Green 状态)，代码符合宪法要求

---

## Phase 1: Foundation (数据结构定义)

**目标**: 定义所有核心数据结构，为后续开发奠定基础

**预计时间**: 2-3 小时

---

### 1.1 GitHub 数据模型

#### 测试任务（无，数据结构无需测试）

#### 实现任务

**Task 1.1.1**: `[P]` 创建 `internal/github/types.go` - 基础类型定义

- **文件**: `internal/github/types.go`
- **内容**:
  ```go
  package github

  import "time"

  // Author 表示 GitHub 用户
  type Author struct {
      Login     string    `json:"login"`
      HTMLURL   string    `json:"html_url"`
      Type      string    `json:"type"`
      CreatedAt time.Time `json:"created_at"`
  }

  // Reaction 表示 Reactions 统计
  type Reaction struct {
      TotalCount int `json:"total_count"`
      PlusOne    int `json:"+1"`
      MinusOne   int `json:"-1"`
      Laugh      int `json:"laugh"`
      Hooray     int `json:"hooray"`
      Confused   int `json:"confused"`
      Heart      int `json:"heart"`
      Rocket     int `json:"rocket"`
      Eyes       int `json:"eyes"`
  }
  ```
- **验收**: 文件创建成功，语法正确

---

**Task 1.1.2**: `[P]` 创建 `internal/github/types.go` - Comment 类型

- **文件**: `internal/github/types.go` (追加)
- **内容**:
  ```go
  // Comment 表示通用评论
  type Comment struct {
      Author    Author     `json:"author"`
      Body      string     `json:"body"`
      CreatedAt time.Time  `json:"created_at"`
      UpdatedAt time.Time  `json:"updated_at"`
      Reactions *Reaction  `json:"reactions,omitempty"`
      IsAnswer  bool       `json:"is_answer,omitempty"`
  }
  ```
- **依赖**: Task 1.1.1
- **验收**: 文件更新成功

---

**Task 1.1.3**: `[P]` 创建 `internal/github/types.go` - Issue 类型

- **文件**: `internal/github/types.go` (追加)
- **内容**:
  ```go
  // Issue 表示 GitHub Issue
  type Issue struct {
      Title      string     `json:"title"`
      Number     int        `json:"number"`
      State      string     `json:"state"`
      Author     Author     `json:"author"`
      Body       string     `json:"body"`
      CreatedAt  time.Time  `json:"created_at"`
      UpdatedAt  time.Time  `json:"updated_at"`
      Comments   []Comment  `json:"comments"`
      Reactions  *Reaction  `json:"reactions,omitempty"`
      Labels     []string   `json:"labels"`
      Milestone  *string    `json:"milestone,omitempty"`
  }
  ```
- **依赖**: Task 1.1.2
- **验收**: 文件更新成功

---

**Task 1.1.4**: `[P]` 创建 `internal/github/types.go` - PullRequest 类型

- **文件**: `internal/github/types.go` (追加)
- **内容**:
  ```go
  // PullRequest 表示 GitHub Pull Request
  type PullRequest struct {
      Title        string     `json:"title"`
      Number       int        `json:"number"`
      State        string     `json:"state"`
      Author       Author     `json:"author"`
      Body         string     `json:"body"`
      CreatedAt    time.Time  `json:"created_at"`
      UpdatedAt    time.Time  `json:"updated_at"`
      MergedAt     *time.Time `json:"merged_at,omitempty"`
      MergedBy     *Author    `json:"merged_by,omitempty"`
      Comments     []Comment  `json:"comments"`
      Reactions    *Reaction  `json:"reactions,omitempty"`
      Additions    int        `json:"additions"`
      Deletions    int        `json:"deletions"`
      ChangedFiles int        `json:"changed_files"`
  }
  ```
- **依赖**: Task 1.1.3
- **验收**: 文件更新成功

---

**Task 1.1.5**: `[P]` 创建 `internal/github/types.go` - Discussion 类型

- **文件**: `internal/github/types.go` (追加)
- **内容**:
  ```go
  // Discussion 表示 GitHub Discussion
  type Discussion struct {
      Title     string     `json:"title"`
      Number    int        `json:"number"`
      State     string     `json:"state"`
      Author    Author     `json:"author"`
      Body      string     `json:"body"`
      CreatedAt time.Time  `json:"created_at"`
      UpdatedAt time.Time  `json:"updated_at"`
      Comments  []Comment  `json:"comments"`
      Answer    *Comment   `json:"answer,omitempty"`
      Category  string     `json:"category,omitempty"`
  }
  ```
- **依赖**: Task 1.1.4
- **验收**: 文件更新成功

---

### 1.2 Parser 数据模型

#### 测试任务（无，数据结构无需测试）

#### 实现任务

**Task 1.2.1**: `[P]` 创建 `internal/parser/types.go`

- **文件**: `internal/parser/types.go`
- **内容**:
  ```go
  package parser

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
- **验收**: 文件创建成功

---

### 1.3 Config 数据模型

#### 测试任务（无，数据结构无需测试）

#### 实现任务

**Task 1.3.1**: `[P]` 创建 `internal/config/config.go`

- **文件**: `internal/config/config.go`
- **内容**:
  ```go
  package config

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
- **验收**: 文件创建成功

---

### 1.4 Converter 数据模型

#### 测试任务（无，数据结构无需测试）

#### 实现任务

**Task 1.4.1**: `[P]` 创建 `internal/converter/types.go`

- **文件**: `internal/converter/types.go`
- **内容**:
  ```go
  package converter

  // Options 转换选项
  type Options struct {
      EnableReactions  bool   // 是否包含 Reactions 信息
      EnableUserLinks  bool   // 是否将用户名渲染为链接
      IncludeYAMLFront bool   // 是否包含 YAML Front Matter (默认 true)
      DateFormat       string // 时间格式 (默认 "2006-01-02 15:04:05 UTC")
  }
  ```
- **验收**: 文件创建成功

---

### 1.5 错误定义

#### 测试任务（无，错误定义无需测试）

#### 实现任务

**Task 1.5.1**: `[P]` 创建 `internal/github/errors.go`

- **文件**: `internal/github/errors.go`
- **内容**:
  ```go
  package github

  import "errors"

  // 错误定义
  var (
      ErrNotFound          = errors.New("resource not found")
      ErrAccessDenied      = errors.New("access denied")
      ErrRateLimitExceeded = errors.New("API rate limit exceeded")
  )
  ```
- **验收**: 文件创建成功

---

**Task 1.5.2**: `[P]` 创建 `internal/parser/errors.go`

- **文件**: `internal/parser/errors.go`
- **内容**:
  ```go
  package parser

  import "errors"

  // 错误定义
  var (
      ErrInvalidURLFormat   = errors.New("invalid URL format")
      ErrUnsupportedURLType = errors.New("unsupported URL type")
  )
  ```
- **验收**: 文件创建成功

---

### Phase 1 验收标准

- [ ] 所有数据结构文件创建成功
- [ ] `go build ./...` 无编译错误
- [ ] 所有类型定义符合 Plan 001 的设计

---

## Phase 2: GitHub Fetcher (API 交互逻辑)

**目标**: 实现 GitHub API 客户端，支持 Issue/PR/Discussion 数据获取

**预计时间**: 1-2 天

**TDD 严格要求**: 每个功能必须先写测试，再写实现

---

### 2.1 Client 基础功能

#### 测试任务

**Task 2.1.1**: `[P]` 创建 `internal/github/client_test.go` 文件

- **文件**: `internal/github/client_test.go`
- **内容**:
  ```go
  package github

  import "testing"

  func TestNewClient(t *testing.T) {
      // TODO: 添加测试用例
      // 1. 测试无 Token 创建
      // 2. 测试有 Token 创建
  }
  ```
- **验收**: 文件创建成功，测试**失败**（Red 状态）

---

#### 实现任务

**Task 2.1.2**: 实现 `internal/github/client.go` - NewClient 函数

- **文件**: `internal/github/client.go`
- **依赖**: Task 2.1.1, Task 1.1.1
- **内容**:
  ```go
  package github

  import (
      "github.com/google/go-github/github"
      "golang.org/x/oauth2"
  )

  // Client 表示 GitHub API 客户端
  type Client struct {
      client *github.Client
      token  string
  }

  // NewClient 创建新的 GitHub API 客户端
  func NewClient(token string) *Client {
      var httpClient *http.Client
      if token != "" {
          ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
          httpClient = oauth2.NewClient(context.Background(), ts)
      }

      return &Client{
          client: github.NewClient(httpClient),
          token:  token,
      }
  }
  ```
- **验收**: Task 2.1.1 的测试**通过**（Green 状态）

---

### 2.2 FetchIssue 功能

#### 测试任务

**Task 2.2.1**: 创建 `internal/github/client_test.go` - FetchIssue 测试

- **文件**: `internal/github/client_test.go` (追加)
- **依赖**: Task 2.1.2
- **内容**: 添加表格驱动测试用例
  ```go
  func TestFetchIssue(t *testing.T) {
      tests := []struct {
          name             string
          owner            string
          repo             string
          number           int
          includeReactions bool
          setupServer      func(*httptest.Server)
          want             *Issue
          wantErr          error
      }{
          // TODO: 添加测试用例
          // 1. 正常获取 Issue
          // 2. Issue 不存在 (404)
          // 3. 速率限制 (403)
          // 4. 网络错误
      }
      // TODO: 实现测试逻辑
  }
  ```
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 2.2.2**: 实现 `internal/github/issue.go` - FetchIssue 函数

- **文件**: `internal/github/issue.go`
- **依赖**: Task 2.2.1, Task 2.1.2
- **内容**:
  ```go
  package github

  import (
      "context"
      "fmt"
  )

  // FetchIssue 获取指定 Issue 的完整信息
  func (c *Client) FetchIssue(owner, repo string, number int, includeReactions bool) (*Issue, error) {
      // 1. 获取 Issue 主数据
      issue, resp, err := c.client.Issues.Get(context.Background(), owner, repo, number)
      if err != nil {
          if resp != nil && resp.StatusCode == 404 {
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
      parsedIssue := &Issue{
          Title:     issue.GetTitle(),
          Number:    issue.GetNumber(),
          State:     issue.GetState(),
          Body:      issue.GetBody(),
          CreatedAt: issue.GetCreatedAt(),
          UpdatedAt: issue.GetUpdatedAt(),
          Comments:  parseComments(comments, includeReactions),
      }

      // TODO: 解析 Author, Reactions, Labels, Milestone

      return parsedIssue, nil
  }

  // parseComments 解析评论列表
  func parseComments(comments []*github.IssueComment, includeReactions bool) []Comment {
      // TODO: 实现
      return nil
  }
  ```
- **验收**: Task 2.2.1 的测试**通过**（Green 状态）

---

**Task 2.2.3**: 完善 `internal/github/issue.go` - Author 和 Reactions 解析

- **文件**: `internal/github/issue.go` (修改)
- **依赖**: Task 2.2.2
- **内容**: 补充 Author 和 Reactions 的解析逻辑
- **验收**: 所有测试通过，Author 信息完整

---

### 2.3 FetchPullRequest 功能

#### 测试任务

**Task 2.3.1**: 创建 `internal/github/client_test.go` - FetchPullRequest 测试

- **文件**: `internal/github/client_test.go` (追加)
- **依赖**: Task 2.2.3
- **内容**: 添加 FetchPullRequest 的表格驱动测试
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 2.3.2**: 实现 `internal/github/pull.go` - FetchPullRequest 函数

- **文件**: `internal/github/pull.go`
- **依赖**: Task 2.3.1
- **内容**:
  ```go
  package github

  import (
      "context"
      "fmt"
  )

  // FetchPullRequest 获取指定 PR 的完整信息
  func (c *Client) FetchPullRequest(owner, repo string, number int, includeReactions bool) (*PullRequest, error) {
      // 1. 获取 PR 主数据
      pr, resp, err := c.client.PullRequests.Get(context.Background(), owner, repo, number)
      if err != nil {
          if resp != nil && resp.StatusCode == 404 {
              return nil, fmt.Errorf("pull request not found: %w", ErrNotFound)
          }
          return nil, fmt.Errorf("failed to fetch pull request: %w", err)
      }

      // 2. 获取 General Comments
      generalComments, _, err := c.client.Issues.ListComments(context.Background(), owner, repo, number, nil)
      if err != nil {
          return nil, fmt.Errorf("failed to fetch general comments: %w", err)
      }

      // 3. 获取 Review Comments
      reviewComments, _, err := c.client.PullRequests.ListComments(context.Background(), owner, repo, number, nil)
      if err != nil {
          return nil, fmt.Errorf("failed to fetch review comments: %w", err)
      }

      // 4. 合并评论并按时间排序
      mergedComments := mergeAndSortComments(generalComments, reviewComments, includeReactions)

      // 5. 转换为内部数据结构
      parsedPR := &PullRequest{
          Title:        pr.GetTitle(),
          Number:       pr.GetNumber(),
          State:        pr.GetState(),
          Body:         pr.GetBody(),
          CreatedAt:    pr.GetCreatedAt(),
          UpdatedAt:    pr.GetUpdatedAt(),
          MergedAt:     pr.GetMergedAt(),
          Comments:     mergedComments,
          Additions:    pr.GetAdditions(),
          Deletions:    pr.GetDeletions(),
          ChangedFiles: pr.GetChangedFiles(),
      }

      // TODO: 解析 Author, MergedBy, Reactions

      return parsedPR, nil
  }

  // mergeAndSortComments 合并并排序评论
  func mergeAndSortComments(general []*github.IssueComment, review []*github.PullRequestComment, includeReactions bool) []Comment {
      // TODO: 实现
      return nil
  }
  ```
- **验收**: Task 2.3.1 的测试**通过**（Green 状态）

---

### 2.4 FetchDiscussion 功能 (GraphQL)

#### 测试任务

**Task 2.4.1**: 创建 `internal/github/client_test.go` - FetchDiscussion 测试

- **文件**: `internal/github/client_test.go` (追加)
- **依赖**: Task 2.3.2
- **内容**: 添加 FetchDiscussion 的表格驱动测试（使用 GraphQL）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 2.4.2**: 实现 `internal/github/discussion.go` - FetchDiscussion 函数

- **文件**: `internal/github/discussion.go`
- **依赖**: Task 2.4.1
- **内容**:
  ```go
  package github

  import (
      "context"
      "fmt"
      "github.com/shurcooL/githubv4"
  )

  // FetchDiscussion 获取指定 Discussion 的完整信息（使用 GraphQL）
  func (c *Client) FetchDiscussion(owner, repo string, number int, includeReactions bool) (*Discussion, error) {
      // 1. 创建 GraphQL 客户端
      var httpClient *http.Client
      if c.token != "" {
          ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: c.token})
          httpClient = oauth2.NewClient(context.Background(), ts)
      }
      graphqlClient := githubv4.NewClient(httpClient)

      // 2. 定义 GraphQL 查询
      type query struct {
          Repository struct {
              Discussion struct {
                  Title     string
                  Body      string
                  State     string
                  Author    struct { Login string }
                  CreatedAt string
                  UpdatedAt string
                  Comments  struct {
                      Nodes []struct {
                          Body      string
                          Author    struct { Login string }
                          CreatedAt string
                          IsAnswer  bool
                      }
                  } `graphql:"comments(first: 100)"`
              } `graphql:"discussion(number: $number)"`
          } `graphql:"repository(owner: $owner, name: $repo)"`
      }

      variables := map[string]interface{}{
          "owner":  githubv4.String(owner),
          "repo":   githubv4.String(repo),
          "number": githubv4.Int(number),
      }

      // 3. 执行查询
      var q query
      err := graphqlClient.Query(context.Background(), &q, variables)
      if err != nil {
          return nil, fmt.Errorf("failed to fetch discussion: %w", err)
      }

      // 4. 转换为内部数据结构
      parsedDiscussion := &Discussion{
          Title:     q.Repository.Discussion.Title,
          Body:      q.Repository.Discussion.Body,
          State:     q.Repository.Discussion.State,
          CreatedAt: parseTime(q.Repository.Discussion.CreatedAt),
          UpdatedAt: parseTime(q.Repository.Discussion.UpdatedAt),
          Comments:  parseDiscussionComments(q.Repository.Discussion.Comments.Nodes),
      }

      // TODO: 解析 Author, Answer, Category, Reactions

      return parsedDiscussion, nil
  }

  // parseDiscussionComments 解析 Discussion 评论
  func parseDiscussionComments(nodes []interface{}) []Comment {
      // TODO: 实现
      return nil
  }
  ```
- **验收**: Task 2.4.1 的测试**通过**（Green 状态）

---

### 2.5 集成测试完善

#### 测试任务

**Task 2.5.1**: 创建 `internal/github/integration_test.go`

- **文件**: `internal/github/integration_test.go`
- **依赖**: Task 2.4.2
- **内容**: 使用真实的 GitHub Issue/PR 进行端到端测试
- **验收**: 测试代码编写完成

---

### Phase 2 验收标准

- [ ] 所有 Fetch 函数测试覆盖率 > 80%
- [ ] `go test ./internal/github/...` 全部通过
- [ ] 集成测试至少测试 1 个真实的 GitHub Issue
- [ ] 错误处理符合宪法要求（显式错误包装）

---

## Phase 3: Markdown Converter (转换逻辑)

**目标**: 将 GitHub 数据转换为 Markdown 格式

**预计时间**: 1-2 天

**TDD 严格要求**: 每个功能必须先写测试，再写实现

---

### 3.1 YAML Front Matter 生成

#### 测试任务

**Task 3.1.1**: `[P]` 创建 `internal/converter/frontmatter_test.go`

- **文件**: `internal/converter/frontmatter_test.go`
- **依赖**: Task 1.4.1
- **内容**:
  ```go
  package converter

  import "testing"

  func TestGenerateYAMLFrontMatter(t *testing.T) {
      tests := []struct {
          name    string
          data    interface{}
          want    []byte
          wantErr error
      }{
          // TODO: 添加测试用例
          // 1. Issue 数据
          // 2. PullRequest 数据
          // 3. Discussion 数据
      }
      // TODO: 实现测试逻辑
  }
  ```
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 3.1.2`: 实现 `internal/converter/frontmatter.go` - generateYAMLFrontMatter 函数

- **文件**: `internal/converter/frontmatter.go`
- **依赖**: Task 3.1.1
- **内容**:
  ```go
  package converter

  import (
      "bytes"
      "fmt"
      "time"
  )

  // generateYAMLFrontMatter 生成 YAML front matter
  func generateYAMLFrontMatter(data interface{}) ([]byte, error) {
      var buf bytes.Buffer

      buf.WriteString("---\n")

      switch v := data.(type) {
      case *github.Issue:
          buf.WriteString(fmt.Sprintf("title: \"%s\"\n", v.Title))
          buf.WriteString(fmt.Sprintf("url: \"https://github.com/.../%d\"\n", v.Number))
          buf.WriteString(fmt.Sprintf("author: \"%s\"\n", v.Author.Login))
          buf.WriteString(fmt.Sprintf("created_at: \"%s\"\n", v.CreatedAt.Format(time.RFC3339)))
          buf.WriteString(fmt.Sprintf("status: \"%s\"\n", v.State))
          buf.WriteString("type: \"issue\"\n")

      case *github.PullRequest:
          // TODO: 实现

      case *github.Discussion:
          // TODO: 实现
      }

      buf.WriteString("---\n")

      return buf.Bytes(), nil
  }
  ```
- **验收**: Task 3.1.1 的测试**通过**（Green 状态）

---

### 3.2 辅助格式化函数

#### 测试任务

**Task 3.2.1**: `[P]` 创建 `internal/converter/formatter_test.go` - formatAuthor 测试

- **文件**: `internal/converter/formatter_test.go`
- **依赖**: Task 1.4.1
- **内容**: 测试 formatAuthor 函数（启用/禁用链接）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

**Task 3.2.2**: `[P]` 创建 `internal/converter/formatter_test.go` - formatReactions 测试

- **文件**: `internal/converter/formatter_test.go` (追加)
- **依赖**: Task 3.2.1
- **内容**: 测试 formatReactions 函数
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

**Task 3.2.3`: `[P]` 创建 `internal/converter/formatter_test.go` - formatComment 测试

- **文件**: `internal/converter/formatter_test.go` (追加)
- **依赖**: Task 3.2.2
- **内容**: 测试 formatComment 函数
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 3.2.4`: 实现 `internal/converter/formatter.go` - formatAuthor 函数

- **文件**: `internal/converter/formatter.go`
- **依赖**: Task 3.2.1
- **内容**:
  ```go
  package converter

  import "fmt"

  // formatAuthor 格式化作者信息
  func formatAuthor(author github.Author, enableLinks bool) string {
      if enableLinks {
          return fmt.Sprintf("[@%s](%s)", author.Login, author.HTMLURL)
      }
      return fmt.Sprintf("@%s", author.Login)
  }
  ```
- **验收**: Task 3.2.1 的测试**通过**（Green 状态）

---

**Task 3.2.5`: 实现 `internal/converter/formatter.go` - formatReactions 函数

- **文件**: `internal/converter/formatter.go` (追加)
- **依赖**: Task 3.2.2
- **内容**:
  ```go
  // formatReactions 格式化 Reactions 信息
  func formatReactions(reactions github.Reaction) string {
      if reactions.TotalCount == 0 {
          return ""
      }
      return fmt.Sprintf("👍 %d  👎 %d  😄 %d  🎉 %d  😲 %d  ❤️ %d  🚀 %d",
          reactions.PlusOne,
          reactions.MinusOne,
          reactions.Laugh,
          reactions.Hooray,
          reactions.Confused,
          reactions.Heart,
          reactions.Rocket,
      )
  }
  ```
- **验收**: Task 3.2.2 的测试**通过**（Green 状态）

---

**Task 3.2.6`: 实现 `internal/converter/formatter.go` - formatComment 函数

- **文件**: `internal/converter/formatter.go` (追加)
- **依赖**: Task 3.2.3
- **内容**:
  ```go
  // formatComment 格式化单条评论
  func formatComment(comment github.Comment, opts *Options) []byte {
      var buf bytes.Buffer

      // 标题
      answerMark := ""
      if comment.IsAnswer {
          answerMark = " ✅ (Answer)"
      }
      fmt.Fprintf(&buf, "### %s - %s%s\n\n",
          formatAuthor(comment.Author, opts.EnableUserLinks),
          comment.CreatedAt.Format(opts.DateFormat),
          answerMark)

      // 正文
      buf.WriteString(comment.Body)
      buf.WriteString("\n")

      // Reactions
      if opts.EnableReactions && comment.Reactions != nil {
          reactions := formatReactions(*comment.Reactions)
          if reactions != "" {
              buf.WriteString("\n" + reactions + "\n")
          }
      }

      return buf.Bytes()
  }
  ```
- **验收**: Task 3.2.3 的测试**通过**（Green 状态）

---

### 3.3 Issue 转换功能

#### 测试任务

**Task 3.3.1**: 创建 `internal/converter/issue_test.go` - ConvertIssue 测试

- **文件**: `internal/converter/issue_test.go`
- **依赖**: Task 3.1.2, Task 3.2.6
- **内容**: 表格驱动测试（正常情况、可选功能）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 3.3.2`: 实现 `internal/converter/issue.go` - ConvertIssue 函数

- **文件**: `internal/converter/issue.go`
- **依赖**: Task 3.3.1
- **内容**:
  ```go
  package converter

  import (
      "bytes"
      "fmt"
  )

  // ConvertIssue 将 Issue 转换为 Markdown
  func ConvertIssue(issue *github.Issue, opts *Options) ([]byte, error) {
      var buf bytes.Buffer

      // 1. YAML Front Matter
      if opts.IncludeYAMLFront {
          fm, err := generateYAMLFrontMatter(issue)
          if err != nil {
              return nil, fmt.Errorf("failed to generate front matter: %w", err)
          }
          buf.Write(fm)
          buf.WriteByte('\n')
      }

      // 2. 标题
      fmt.Fprintf(&buf, "# %s - #%d\n\n", issue.Title, issue.Number)
      fmt.Fprintf(&buf, "**Status:** %s | **Author:** %s | **Created:** %s\n\n",
          issue.State,
          formatAuthor(issue.Author, opts.EnableUserLinks),
          issue.CreatedAt.Format(opts.DateFormat))

      // 3. 正文
      buf.WriteString("## Description\n\n")
      buf.WriteString(issue.Body)
      buf.WriteString("\n\n")

      // 4. Reactions
      if opts.EnableReactions && issue.Reactions != nil {
          reactions := formatReactions(*issue.Reactions)
          if reactions != "" {
              buf.WriteString(reactions + "\n\n")
          }
      }

      // 5. 评论
      buf.WriteString("## Comments\n\n")
      for _, comment := range issue.Comments {
          buf.Write(formatComment(comment, opts))
          buf.WriteString("\n")
      }

      return buf.Bytes(), nil
  }
  ```
- **验收**: Task 3.3.1 的测试**通过**（Green 状态）

---

### 3.4 PullRequest 转换功能

#### 测试任务

**Task 3.4.1**: 创建 `internal/converter/pull_test.go` - ConvertPullRequest 测试

- **文件**: `internal/converter/pull_test.go`
- **依赖**: Task 3.3.2
- **内容**: 表格驱动测试
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 3.4.2`: 实现 `internal/converter/pull.go` - ConvertPullRequest 函数

- **文件**: `internal/converter/pull.go`
- **依赖**: Task 3.4.1
- **内容**: 类似 ConvertIssue，增加 Merged 状态处理
- **验收**: Task 3.4.1 的测试**通过**（Green 状态）

---

### 3.5 Discussion 转换功能

#### 测试任务

**Task 3.5.1**: 创建 `internal/converter/discussion_test.go` - ConvertDiscussion 测试

- **文件**: `internal/converter/discussion_test.go`
- **依赖**: Task 3.4.2
- **内容**: 表格驱动测试（包含 Answer 标记）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 3.5.2`: 实现 `internal/converter/discussion.go` - ConvertDiscussion 函数

- **文件**: `internal/converter/discussion.go`
- **依赖**: Task 3.5.1
- **内容**: 类似 ConvertIssue，将 Comments 改为 Replies 标题
- **验收**: Task 3.5.1 的测试**通过**（Green 状态）

---

### Phase 3 验收标准

- [ ] 所有转换函数测试覆盖率 > 85%
- [ ] `go test ./internal/converter/...` 全部通过
- [ ] 输出 Markdown 格式符合 Spec 0073 定义
- [ ] YAML Front Matter 格式正确

---

## Phase 4: CLI Assembly (命令行入口集成)

**目标**: 集成所有模块，实现完整的 CLI 工具

**预计时间**: 1 天

**TDD 严格要求**: 每个功能必须先写测试，再写实现

---

### 4.1 Config 加载

#### 测试任务

**Task 4.1.1`: 创建 `internal/config/loader_test.go` - LoadConfig 测试

- **文件**: `internal/config/loader_test.go`
- **依赖**: Task 1.3.1
- **内容**: 表格驱动测试（参数解析、环境变量）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 4.1.2`: 实现 `internal/config/loader.go` - LoadConfig 函数

- **文件**: `internal/config/loader.go`
- **依赖**: Task 4.1.1
- **内容**:
  ```go
  package config

  import (
      "flag"
      "os"
      "strings"
  )

  // LoadConfig 从命令行参数和环境变量加载配置
  func LoadConfig(args []string) (*Config, error) {
      cfg := &Config{
          GitHubToken: os.Getenv("GITHUB_TOKEN"),
      }

      flags := flag.NewFlagSet("issue2md", flag.ContinueOnError)
      flags.BoolVar(&cfg.EnableReactions, "enable-reactions", false, "Include reactions")
      flags.BoolVar(&cfg.EnableUserLinks, "enable-user-links", false, "Enable user links")

      if err := flags.Parse(args); err != nil {
          return nil, err
      }

      positional := flags.Args()
      if len(positional) < 1 {
          return nil, strings.New("missing required argument: <url>")
      }

      cfg.URL = positional[0]
      if len(positional) > 1 {
          cfg.OutputFile = positional[1]
      }

      return cfg, nil
  }
  ```
- **验收**: Task 4.1.1 的测试**通过**（Green 状态）

---

**Task 4.1.3`: 实现 `internal/config/config.go` - Validate 函数

- **文件**: `internal/config/config.go` (追加)
- **依赖**: Task 4.1.2
- **内容**:
  ```go
  // Validate 验证配置的有效性
  func (c *Config) Validate() error {
      if c.URL == "" {
          return errors.New("URL is required")
      }
      return nil
  }
  ```
- **验收**: 手动测试验证

---

### 4.2 Parser 实现

#### 测试任务

**Task 4.2.1`: 创建 `internal/parser/parser_test.go` - ParseURL 测试

- **文件**: `internal/parser/parser_test.go`
- **依赖**: Task 1.2.1, Task 1.5.2
- **内容**: 表格驱动测试（Issue/PR/Discussion URL、无效 URL）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 4.2.2`: 实现 `internal/parser/parser.go` - ParseURL 函数

- **文件**: `internal/parser/parser.go`
- **依赖**: Task 4.2.1
- **内容**:
  ```go
  package parser

  import (
      "regexp"
      "net/url"
      "strconv"
  )

  // URL 正则表达式
  var (
      issueURLPattern       = regexp.MustCompile(`^/([^/]+)/([^/]+)/issues/(\d+)$`)
      pullURLPattern        = regexp.MustCompile(`^/([^/]+)/([^/]+)/pull/(\d+)$`)
      discussionURLPattern  = regexp.MustCompile(`^/([^/]+)/([^/]+)/discussions/(\d+)$`)
  )

  // ParseURL 解析 GitHub URL 并识别类型
  func ParseURL(rawURL string) (*ParsedURL, error) {
      u, err := url.Parse(rawURL)
      if err != nil {
          return nil, fmt.Errorf("%w: %v", ErrInvalidURLFormat, err)
      }

      if u.Host != "github.com" {
          return nil, ErrUnsupportedURLType
      }

      // 尝试匹配 Issue URL
      if matches := issueURLPattern.FindStringSubmatch(u.Path); matches != nil {
          number, _ := strconv.Atoi(matches[3])
          return &ParsedURL{
              Type:   TypeIssue,
              Owner:  matches[1],
              Repo:   matches[2],
              Number: number,
              Original: rawURL,
          }, nil
      }

      // TODO: 实现 Pull 和 Discussion 匹配

      return nil, ErrUnsupportedURLType
  }
  ```
- **验收**: Task 4.2.1 的测试**通过**（Green 状态）

---

### 4.3 CLI 主流程

#### 测试任务

**Task 4.3.1`: 创建 `internal/cli/cli_test.go` - Execute 测试

- **文件**: `internal/cli/cli_test.go`
- **依赖**: Task 4.1.3, Task 4.2.2, Task 3.5.2
- **内容**: 集成测试（模拟 stdin/stdout）
- **验收**: 测试代码编写完成，运行时**失败**（Red 状态）

---

#### 实现任务

**Task 4.3.2`: 实现 `internal/cli/cli.go` - Execute 函数

- **文件**: `internal/cli/cli.go`
- **依赖**: Task 4.3.1
- **内容**:
  ```go
  package cli

  import (
      "fmt"
      "os"
  )

  // Execute 执行转换并输出
  func Execute(cfg *config.Config) error {
      // 1. 解析 URL
      parsedURL, err := parser.ParseURL(cfg.URL)
      if err != nil {
          return err
      }

      // 2. 创建 GitHub 客户端
      client := github.NewClient(cfg.GitHubToken)

      // 3. 获取数据
      var data interface{}
      opts := &converter.Options{
          EnableReactions:  cfg.EnableReactions,
          EnableUserLinks:  cfg.EnableUserLinks,
          IncludeYAMLFront: true,
      }

      switch parsedURL.Type {
      case parser.TypeIssue:
          data, err = client.FetchIssue(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
      case parser.TypePull:
          data, err = client.FetchPullRequest(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
      case parser.TypeDiscussion:
          data, err = client.FetchDiscussion(parsedURL.Owner, parsedURL.Repo, parsedURL.Number, cfg.EnableReactions)
      default:
          return fmt.Errorf("unsupported URL type: %s", parsedURL.Type)
      }

      if err != nil {
          return err
      }

      // 4. 转换为 Markdown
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
          return err
      }

      // 5. 输出
      if cfg.OutputFile != "" {
          return os.WriteFile(cfg.OutputFile, markdown, 0644)
      }

      _, err = os.Stdout.Write(markdown)
      return err
  }
  ```
- **验收**: Task 4.3.1 的测试**通过**（Green 状态）

---

**Task 4.3.3`: 实现 `internal/cli/cli.go` - Run 函数

- **文件**: `internal/cli/cli.go` (追加)
- **依赖**: Task 4.3.2
- **内容**:
  ```go
  // Run 执行 CLI 主逻辑
  func Run() int {
      cfg, err := config.LoadConfig(os.Args[1:])
      if err != nil {
          fmt.Fprintf(os.Stderr, "Error: %v\n", err)
          return 1
      }

      if err := cfg.Validate(); err != nil {
          fmt.Fprintf(os.Stderr, "Error: %v\n", err)
          return 1
      }

      if err := Execute(cfg); err != nil {
          fmt.Fprintf(os.Stderr, "Error: %v\n", err)
          return 1
      }

      return 0
  }
  ```
- **验收**: 手动测试验证

---

**Task 4.3.4`: 实现 `internal/cli/help.go` - 帮助信息

- **文件**: `internal/cli/help.go`
- **依赖**: Task 4.3.3
- **内容**: 生成 --help 信息
- **验收**: `issue2md --help` 输出正确

---

### 4.4 主入口

#### 实现任务（无需测试，简单调用）

**Task 4.4.1`: 创建 `cmd/issue2md/main.go`

- **文件**: `cmd/issue2md/main.go`
- **依赖**: Task 4.3.3
- **内容**:
  ```go
  package main

  import (
      "os"

      "github.com/bigwhite/issue2md/internal/cli"
  )

  func main() {
      os.Exit(cli.Run())
  }
  ```
- **验收**: `go build cmd/issue2md/main.go` 成功

---

### Phase 4 验收标准

- [ ] `go build cmd/issue2md/main.go` 编译成功
- [ ] `./issue2md https://github.com/...` 输出正确
- [ ] `./issue2md <url> output.md` 文件生成正确
- [ ] 错误信息清晰友好

---

## 总结

### 任务统计

| Phase | 任务数量 | 测试任务 | 实现任务 | 预计时间 |
|-------|---------|---------|---------|---------|
| Phase 1 | 13 | 0 | 13 | 2-3 小时 |
| Phase 2 | 15 | 7 | 8 | 1-2 天 |
| Phase 3 | 14 | 7 | 7 | 1-2 天 |
| Phase 4 | 14 | 4 | 10 | 1 天 |
| **总计** | **56** | **18** | **38** | **3-6 天** |

### 依赖关系图

```
Phase 1 (Foundation)
    ├─ Task 1.1.x (数据结构)
    ├─ Task 1.2.x (Parser 类型)
    ├─ Task 1.3.x (Config 类型)
    ├─ Task 1.4.x (Converter 类型)
    └─ Task 1.5.x (错误定义)
         ↓
Phase 2 (GitHub Fetcher)
    ├─ Task 2.1.x (Client)
    ├─ Task 2.2.x (FetchIssue) ← 依赖 2.1
    ├─ Task 2.3.x (FetchPullRequest) ← 依赖 2.2
    ├─ Task 2.4.x (FetchDiscussion) ← 依赖 2.3
    └─ Task 2.5.x (集成测试)
         ↓
Phase 3 (Converter)
    ├─ Task 3.1.x (YAML Front Matter)
    ├─ Task 3.2.x (格式化函数) ← 可并行
    ├─ Task 3.3.x (Issue) ← 依赖 3.1, 3.2
    ├─ Task 3.4.x (PullRequest) ← 依赖 3.3
    └─ Task 3.5.x (Discussion) ← 依赖 3.4
         ↓
Phase 4 (CLI Assembly)
    ├─ Task 4.1.x (Config) ← 可并行
    ├─ Task 4.2.x (Parser) ← 可并行
    ├─ Task 4.3.x (CLI) ← 依赖 4.1, 4.2, Phase 3
    └─ Task 4.4.x (main.go)
```

### 并行执行机会

- **Phase 1 全部**: 所有数据结构定义可并行
- **Phase 2.1-2.4**: FetchIssue/FetchPullRequest/FetchDiscussion 可串行，但测试可并行编写
- **Phase 3.2**: formatAuthor/formatReactions/formatComment 可并行
- **Phase 4.1-4.2**: Config 和 Parser 可并行

### TDD 检查清单

每个实现任务完成后，必须确认：

- [ ] 对应的测试已编写（在实现之前）
- [ ] 所有测试通过（`go test`）
- [ ] 错误处理符合宪法（`fmt.Errorf("...: %w", err)`）
- [ ] 无全局变量
- [ ] 无忽略的错误
- [ ] 代码符合 Go 最佳实践

---

**下一步**: 从 Phase 1, Task 1.1.1 开始实施
