# Spec 001: 核心功能 - GitHub 内容转 Markdown 工具

**版本:** 1.0
**状态:** 待实施
**优先级:** P0 (MVP)
**创建日期:** 2025-01-06

---

## 用户故事

### CLI 工具 (MVP)

**作为一名** 开发者或技术写作者

**我想要** 通过一个简单的命令行工具，将 GitHub Issue/PR/Discussion 的 URL 转换为本地 Markdown 文件

**以便于**
- 归档重要的技术讨论和决策过程
- 在离线环境中查阅 GitHub 内容
- 将 GitHub 讨论转化为项目文档或知识库
- 备份重要的 Issue 和 PR 内容

### Web 界面 (未来功能)

**作为一名** 非技术用户

**我想要** 通过一个 Web 界面，输入 GitHub URL 即可下载 Markdown 文件

**以便于** 无需安装命令行工具也能使用此功能

> **注:** Web 界面作为未来的用户故事，不包含在 MVP 范围内。

---

## 功能性需求

### 1. URL 解析与识别

#### 1.1 自动类型识别
工具必须能够自动识别并解析以下类型的 GitHub URL：

**Issue URL 格式:**
- `https://github.com/<owner>/<repo>/issues/<number>`
- `https://github.com/<owner>/<repo>/pull/<number>/comments` (特殊情况)

**Pull Request URL 格式:**
- `https://github.com/<owner>/<repo>/pull/<number>`

**Discussion URL 格式:**
- `https://github.com/<owner>/<repo>/discussions/<number>`

**需求:**
- 用户**不需要**手动指定内容类型（如 `--type issue`）
- 工具应通过 URL 结构自动判断
- 如果 URL 无法识别为以上任何类型，应返回明确的错误信息

#### 1.2 URL 验证
- 必须验证 URL 格式的合法性
- 必须验证资源是否存在（通过 API 调用）
- 如果资源不存在或无权访问，应在 stderr 输出错误并退出（exit code 1）

---

### 2. GitHub API 集成

#### 2.1 API 使用策略
- **使用 GitHub REST API v3** 获取数据
- API endpoint: `https://api.github.com/`

#### 2.2 认证机制
- **默认模式:** 无认证访问（仅支持公开仓库）
- **Token 认证:** 通过环境变量 `GITHUB_TOKEN` 传入 Personal Access Token (PAT)
  - 如果设置了 `GITHUB_TOKEN`，使用该 Token 进行 API 调用
  - Token 可以提高 API 速率限制（从 60次/小时 提升到 5000次/小时）
  - **不提供** `--token` 命令行参数，防止在 Shell 历史中泄露密钥

#### 2.3 速率限制处理
- 如果超出 API 速率限制，直接透传 GitHub API 的错误信息给用户
- 不实现自动重试机制，保持工具轻量
- 在文档中说明速率限制的影响

---

### 3. 内容提取规则

#### 3.1 Issue 内容
必须包含:
- 标题
- 作者 (author)
- 创建时间 (created_at)
- 状态 (Open/Closed)
- 正文内容
- 所有评论 (comments)

可选包含 (通过 Flag 控制):
- Reactions (主楼和评论的点赞等反应)

#### 3.2 Pull Request 内容
必须包含:
- 标题
- 作者
- 创建时间
- 状态 (Open/Closed/Merged)
- 正文描述 (description)
- 所有评论和审查意见

**明确排除:**
- ~~代码变更 (diff)~~
- ~~提交历史 (commits)~~

**评论类型处理:**
- General comments: PR 页面底部的普通评论
- Review comments: 代码审查时的评论（只保留评论文本，不展示代码 diff）
- **统一按时间正序平铺展示**，不按 Review 分组

#### 3.3 Discussion 内容
必须包含:
- 标题
- 作者
- 创建时间
- 状态 (Open/Closed)
- 正文内容
- 所有回复 (replies)

**特殊处理:**
- 如果某个回复被标记为 **Answer**，在 Markdown 中使用引用块或 Emoji 显著标记

---

### 4. 命令行接口设计

#### 4.1 基本语法
```bash
issue2md [flags] <url> [output_file]
```

#### 4.2 位置参数
- `<url>` (必需): GitHub Issue/PR/Discussion 的 URL
- `[output_file]` (可选): 输出文件路径
  - 如果不提供，输出到 stdout
  - 如果提供，写入指定文件

#### 4.3 Flags (选项)

| Flag | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `-enable-reactions` | bool | false | 是否包含 Reactions 信息 |
| `-enable-user-links` | bool | false | 是否将用户名渲染为 GitHub 主页链接 |
| `-h, --help` | - | - | 显示帮助信息 |
| `-v, --version` | - | - | 显示版本信息 |

#### 4.4 使用示例
```bash
# 输出到 stdout (默认)
issue2md https://github.com/owner/repo/issues/123

# 输出到文件
issue2md https://github.com/owner/repo/issues/123 issue-123.md

# 使用可选功能
issue2md -enable-reactions -enable-user-links \
  https://github.com/owner/repo/pull/456 pr-456.md

# 使用 Token (通过环境变量)
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
issue2md https://github.com/owner/repo/discussions/78 discussion.md
```

---

### 5. Markdown 输出格式

#### 5.1 文档结构
```markdown
---
title: "[Issue/PR/Discussion Title]"
url: "https://github.com/owner/repo/issues/123"
author: "@username"
created_at: "2024-01-06T10:30:00Z"
status: "open"
type: "issue"
---

# [Title] - #123

**Status:** Open | **Author:** @username | **Created:** 2024-01-06 10:30:00 UTC

## Description

这里是 Issue/PR/Discussion 的正文内容...

## Comments

### @user1 - 2024-01-06 12:00:00 UTC

第一条评论内容...

### @user2 - 2024-01-06 14:30:00 UTC

第二条评论内容...
```

#### 5.2 YAML Front Matter
必须包含以下元数据:
- `title`: 标题
- `url`: 原始 GitHub URL
- `author`: 作者用户名 (格式: `@username`)
- `created_at`: ISO 8601 格式时间戳
- `status`: 状态 (`open`, `closed`, `merged`)
- `type`: 类型 (`issue`, `pull`, `discussion`)

#### 5.3 内容格式规范
- **正文和评论:** 保留原始 GitHub Flavored Markdown 格式
- **代码块:** 保持原始格式（包括语言标识）
- **图片/附件:** 保留原始 URL，**不下载**到本地
- **用户链接:**
  - 默认: 纯文本 `@username`
  - 启用 `-enable-user-links`: `[@username](https://github.com/username)`

#### 5.4 Reactions 格式 (可选)
如果启用 `-enable-reactions`，在主楼或评论下方添加:
```markdown
👍 3  👎 1  😄 2  🎉 5  😲 0  ❤️ 4  🚀 1
```

#### 5.5 Discussion Answer 标记
如果 Discussion 回复被标记为 Answer:
```markdown
### @user3 - 2024-01-06 16:00:00 UTC ✅ (Answer)

这个回复被标记为答案...
```

---

## 非功能性需求

### 1. 架构设计原则

#### 1.1 模块化解耦
根据项目宪法的**简单性原则**，架构设计必须:
- 将 URL 解析、API 调用、Markdown 生成分离为独立模块
- 每个模块职责单一，便于测试和维护
- 避免过度抽象，优先使用 Go 标准库

#### 1.2 包结构建议
```
internal/
├── url/          # URL 解析和识别
├── github/       # GitHub API 客户端
├── formatter/    # Markdown 生成器
└── cmd/          # 命令行入口
```

### 2. 错误处理

根据项目宪法的**明确性原则**:
- **所有错误必须被显式处理**
- 错误传递使用 `fmt.Errorf("...: %w", err)` 进行包装
- 用户可见的错误信息应清晰、可操作

**错误处理规范:**

| 错误场景 | 退出码 | 错误信息 (stderr) |
|---------|--------|------------------|
| URL 无效或格式错误 | 1 | `Error: invalid URL format: ...` |
| 资源不存在或无权访问 | 1 | `Error: resource not found or access denied: ...` |
| 网络请求失败 | 1 | `Error: failed to fetch data: ...` |
| API 速率限制超出 | 1 | `Error: GitHub API rate limit exceeded. Please set GITHUB_TOKEN environment variable.` |
| 内容为空 | 0 | 输出仅包含元数据的 Markdown |

### 3. 性能要求
- 单个 Issue/PR/Discussion 转换时间应在 **5 秒内** (正常网络环境)
- 内存占用应 < **50 MB**

### 4. 依赖管理
根据项目宪法的**标准库优先原则**:
- HTTP 客户端使用 `net/http`
- JSON 解析使用 `encoding/json`
- 模板引擎使用 `text/template`
- **避免引入第三方 HTTP 客户端库**

---

## 验收标准 (Acceptance Criteria)

### AC-001: Issue 转换
**Given** 一个有效的 GitHub Issue URL
**When** 执行 `issue2md <issue-url>`
**Then**
- 输出包含完整的 YAML Front Matter
- 输出包含 Issue 标题、作者、状态、创建时间
- 输出包含 Issue 正文内容
- 输出包含所有评论（按时间正序）
- 输出格式符合 GitHub Flavored Markdown 规范

### AC-002: PR 转换
**Given** 一个有效的 GitHub PR URL
**When** 执行 `issue2md <pr-url>`
**Then**
- 输出包含 PR 标题、作者、状态、创建时间
- 输出包含 PR 描述
- 输出包含所有评论（包括 General 和 Review comments）
- **不包含**代码变更或提交历史
- 所有评论按时间正序平铺展示

### AC-003: Discussion 转换
**Given** 一个有效的 GitHub Discussion URL
**When** 执行 `issue2md <discussion-url>`
**Then**
- 输出包含 Discussion 标题、作者、状态、创建时间
- 输出包含 Discussion 正文
- 输出包含所有回复
- 被标记为 Answer 的回复有显著标记

### AC-004: 自动 URL 识别
**Given** 三种类型的 GitHub URL (Issue/PR/Discussion)
**When** 分别执行 `issue2md <url>`
**Then**
- 工具自动识别 URL 类型
- 无需手动指定 `--type` 参数
- 输出符合对应类型的格式要求

### AC-005: 可选功能
**Given** 一个 GitHub Issue URL
**When** 执行 `issue2md -enable-reactions -enable-user-links <issue-url>`
**Then**
- 输出包含 Reactions 信息（主楼和评论）
- 用户名渲染为 `[@username](https://github.com/username)` 格式

### AC-006: 输出到文件
**Given** 一个 GitHub Issue URL
**When** 执行 `issue2md <issue-url> output.md`
**Then**
- 文件 `output.md` 被创建
- 文件内容包含完整的 Markdown 输出
- Stdout 无输出

### AC-007: GitHub Token 认证
**Given** 设置了环境变量 `GITHUB_TOKEN`
**When** 执行 `issue2md <issue-url>`
**Then**
- API 请求携带 Token 进行认证
- 能够访问私有仓库（如果 Token 有权限）

### AC-008: 错误处理 - 无效 URL
**Given** 一个无效的 GitHub URL
**When** 执行 `issue2md <invalid-url>`
**Then**
- 程序退出，exit code 为 1
- Stderr 输出清晰的错误信息
- Stdout 无输出

### AC-009: 错误处理 - 资源不存在
**Given** 一个不存在资源的 GitHub URL
**When** 执行 `issue2md <non-existent-url>`
**Then**
- 程序退出，exit code 为 1
- Stderr 输出 "resource not found" 相关错误

### AC-010: 帮助和版本信息
**Given** 执行 `issue2md --help`
**Then**
- 显示完整的帮助信息
- 包含用法示例和所有 Flags 说明

**Given** 执行 `issue2md --version`
**Then**
- 显示版本号

---

## 输出格式示例

### 示例 1: Issue (完整版)

```markdown
---
title: "feat: Add support for GitHub Issues"
url: "https://github.com/bigwhite/issue2md/issues/1"
author: "@bigwhite"
created_at: "2024-01-06T10:30:00Z"
status: "open"
type: "issue"
---

# feat: Add support for GitHub Issues - #1

**Status:** Open | **Author:** @bigwhite | **Created:** 2024-01-06 10:30:00 UTC

## Description

We need to implement support for converting GitHub Issues to Markdown format.

### Requirements

- Parse GitHub Issue URL
- Fetch issue data via GitHub API
- Generate Markdown with comments

## Comments

### @user1 - 2024-01-06 12:00:00 UTC

Great idea! I'd like to help with this.

### @user2 - 2024-01-06 14:30:00 UTC

Should we also support PRs? I think that would be useful.

### @bigwhite - 2024-01-06 15:00:00 UTC

> @user2 Good point! Let's add PR support in the MVP scope.

👍 2  🎉 1
```

### 示例 2: Pull Request (启用用户链接)

```markdown
---
title: "Implement markdown formatter"
url: "https://github.com/bigwhite/issue2md/pull/42"
author: "@contributor"
created_at: "2024-01-05T09:15:00Z"
status: "merged"
type: "pull"
---

# Implement markdown formatter - #42

**Status:** Merged | **Author:** [@contributor](https://github.com/contributor) | **Created:** 2024-01-05 09:15:00 UTC

## Description

This PR implements the markdown formatter module as discussed in #23.

## Changes

- Added `internal/formatter` package
- Implemented YAML front matter generation
- Added unit tests

## Comments

### [@reviewer1](https://github.com/reviewer1) - 2024-01-05 10:00:00 UTC

LGTM! Just one minor comment: should we add more validation?

### [@contributor](https://github.com/contributor) - 2024-01-05 11:00:00 UTC

> @reviewer1 Good suggestion! Added validation in the latest commit.

### [@reviewer1](https://github.com/reviewer1) - 2024-01-05 11:30:00 UTC

Thanks! Approved.

👍 3  🚀 2  ❤️ 1
```

### 示例 3: Discussion (带 Answer)

```markdown
---
title: "How to handle rate limiting?"
url: "https://github.com/bigwhite/issue2md/discussions/7"
author: "@newuser"
created_at: "2024-01-04T08:00:00Z"
status: "open"
type: "discussion"
---

# How to handle rate limiting? - #7

**Status:** Open | **Author:** @newuser | **Created:** 2024-01-04 08:00:00 UTC

## Description

I'm getting rate limit errors when using this tool. Is there a way to avoid this?

## Replies

### @experienced_user - 2024-01-04 09:00:00 UTC

You can set the `GITHUB_TOKEN` environment variable to increase the rate limit.

### @newuser - 2024-01-04 09:30:00 UTC

Thanks! Where do I get the token?

### @experienced_user - 2024-01-04 10:00:00 UTC ✅ (Answer)

> @newuser You can create a Personal Access Token at https://github.com/settings/tokens

Just make sure to give it the `public_repo` scope if you only need to access public repositories.

👍 5  🎉 2
```

---

## 实施建议

### 开发顺序
1. **Phase 1: URL 解析模块** (1-2天)
   - 实现 URL 识别和验证
   - 单元测试覆盖三种 URL 类型

2. **Phase 2: GitHub API 客户端** (2-3天)
   - 实现基本 API 调用
   - 添加 Token 认证支持
   - 集成测试（需要 mock 或实际 API）

3. **Phase 3: Markdown 生成器** (2-3天)
   - 实现 YAML Front Matter 生成
   - 实现内容格式化
   - 添加可选功能（Reactions, 用户链接）

4. **Phase 4: CLI 集成** (1-2天)
   - 实现命令行参数解析
   - 集成所有模块
   - 错误处理完善

5. **Phase 5: 测试与文档** (1-2天)
   - 端到端测试
   - 编写 README 和使用文档

**总计:** 约 7-12 天

### 测试策略
根据项目宪法的**测试先行铁律**:
- 优先编写**表格驱动测试 (Table-Driven Tests)**
- 优先编写**集成测试**，使用真实的 GitHub API (或使用 httptest.Server)
- 避免过度使用 Mocks

### 依赖库建议
遵循**标准库优先原则**，仅在最必要时引入第三方库:
- 标准库: `net/http`, `encoding/json`, `text/template`, `flag`
- 可能的第三方依赖:
  - CLI 框架: 考虑使用 `cobra` (如果 `flag` 包不足以满足需求)
  - 测试辅助: `testify/assert` (可选)

---

## 变更历史

| 版本 | 日期 | 变更内容 | 作者 |
|------|------|---------|------|
| 1.0 | 2025-01-06 | 初始版本 | Claude + User |

---

## 附录

### A. GitHub API Endpoints 参考

**Issue:**
- GET `/repos/{owner}/{repo}/issues/{issue_number}`
- GET `/repos/{owner}/{repo}/issues/{issue_number}/comments`

**Pull Request:**
- GET `/repos/{owner}/{repo}/pulls/{pull_number}`
- GET `/repos/{owner}/{repo}/pulls/{pull_number}/comments`
- GET `/repos/{owner}/{repo}/issues/{issue_number}/comments` (通用评论)

**Discussion:**
- GraphQL API (Note: REST API 对 Discussion 支持有限，可能需要使用 GraphQL)

### B. 相关资源
- [GitHub REST API 文档](https://docs.github.com/en/rest)
- [GitHub GraphQL API 文档](https://docs.github.com/en/graphql)
- [YAML Front Matter 规范](https://jekyllrb.com/docs/front-matter/)
- [GitHub Flavored Markdown 规范](https://github.github.com/gfm/)
