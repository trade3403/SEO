# SEO — AI 自动化运营平台

状态：A01 工程骨架 CI 已通过；A02 认证候选待 CI。查看 STATUS 获取最新验收记录。

面向独立开发者及多网站运营团队的自托管平台：发现热点、新词和长尾词 → 验证需求 → 监控竞品 → SEO 审计 → 内容与研发任务 → 人工审批 → 发布 → 监控收录、流量、转化及收入。

## 文档导航

- [产品功能与需求](docs/PRODUCT_REQUIREMENTS.md)
- [技术架构与数据采集设计](docs/TECH_ARCHITECTURE.md)
- [版本研发路线与验收](docs/ROADMAP.md)
- [研发状态与下一步](docs/STATUS.md)
- [AI 研发协作规范](AGENTS.md)
- [开发和启动说明](docs/DEVELOPMENT.md)

## 技术栈

- 管理后台：React + TypeScript + Ant Design + Pro Components（不使用 Vue），Vite、React Router、TanStack Query、Zustand、Ant Design Charts。
- 服务端：Go + PostgreSQL；数据库任务队列及 Go Worker。
- 采集：官方 API 优先，合规 HTTP 次之，Chrome/Chromium + Playwright 为动态网页和已授权内容的补充；独立 Profile、noVNC 人工接管。
- 运维：Docker Compose、GitHub Actions、MCP、Codex/GitHub 研发任务闭环。

## 约束

优先低成本、自托管及免费额度；不依赖付费 Runner，不自动绕过验证码、访问控制或平台限制。不将模拟数据标记为真实指标，不自动向外部发布、修改生产项目或收费。初期优先交付关键词发现、竞争情报、SEO 审计与任务生成；其他模块逐步实现。

文档是规划而非已交付功能；具体来源权限、第三方接口、容量及 BrowseAI 可复用代码待实测确认。
