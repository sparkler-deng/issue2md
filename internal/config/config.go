package config

// Config 表示应用配置
type Config struct {
	// GitHub 配置
	GitHubToken string // GitHub Personal Access Token（从环境变量 GITHUB_TOKEN 读取）

	// 转换选项
	EnableReactions bool // 是否包含 Reactions 信息
	EnableUserLinks bool // 是否将用户名渲染为 GitHub 主页链接

	// 输出配置
	OutputFile string // 输出文件路径，空字符串表示输出到 stdout
	URL        string // 输入的 GitHub URL

	// 版本信息（构建时注入，可选）
	Version   string // 版本号
	BuildTime string // 构建时间
	CommitSHA string // Git Commit SHA
}
