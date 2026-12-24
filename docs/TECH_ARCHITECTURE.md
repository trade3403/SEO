# 技术架构与实现设计

版本：规划基线 1.0。以下组件、接口、表结构与容量都是拟定方案，尚未实现或压测。

## 1. 技术栈

| 层 | 选型 |
|---|---|
| Web 管理端 | React + TypeScript + Ant Design + Pro Components，Vite、React Router、Ant Design Charts、TanStack Query、Zustand |
| API 和业务服务 | Go，REST + OpenAPI；初期模块化单体 |
| 数据库与队列 | PostgreSQL；事务队列 + Go Worker，必要时扩展对象存储/消息队列 |
| 浏览器节点 | Node.js/TypeScript Playwright、Chrome/Chromium、Linux Xvfb、noVNC |
| HTTP 采集 | Go HTTP 客户端，站点安全校验、解析、缓存及快照 |
| AI 层 | 可配置模型适配器、结构化输出、MCP 服务、Codex 研发任务 |
| 交付 | Docker Compose，GitHub Actions，开发/测试/生产配置隔离 |

优先免费开源组件、官方免费额度与自托管。版本锁定、许可、安全维护、API 资格、成本需在实现阶段验证。前端只使用 React，禁止替换成 Vue。BrowseAI（trade3403/browseai）可作为浏览器节点、任务队列及 VNC 安全设计参考；不假设代码可直接复用，不修改或耦合该仓库，实际复用前检查接口、许可及安全条件。

## 2. 部署拓扑

```mermaid
flowchart TD
  U[React Ant Design 控制台] --> A[Go API / 鉴权]
  A --> P[(PostgreSQL)]
  A --> Q[任务调度]
  Q --> P
  W[Go Worker] --> P
  W --> E[API / HTTP 采集适配器]
  W --> B[独立浏览器节点]
  B --> C[Chrome / Playwright / Profile]
  U --> V[短效授权远程接管网关]
  V --> B
  E --> S[快照与证据]
  B --> S
  S --> K[关键词 / 竞品 / SEO 分析]
  K --> P
  K --> AI[AI 分析及报告]
  AI --> H[人工审核与任务]
  H --> G[Codex / GitHub / CI]
  G --> A
```

管理中心与采集节点解耦，节点主动连接或采用认证任务领取；单机可用 Compose 部署，多节点横向扩展。数据库不直接暴露公网，远程浏览器访问经网关认证；不得将调试端口、VNC、Profile 当公网服务。

## 3. 建议仓库结构

```text
backend/
  cmd/api/
  cmd/worker/
  internal/{auth,projects,scheduler,collector,keyword,competitor,seo,report,github}/
frontend/
browser-worker/
mcp-server/
migrations/
deploy/
docs/
.github/workflows/
AGENTS.md
```

关键词、SEO、采集引擎先实现为 Go 内部模块，量大后可独立部署。通过版本化任务协议解耦浏览器 Node Worker。

## 4. 数据库模型（拟定）

| 表/聚合 | 核心字段 |
|---|---|
| users, sessions, roles, project_members | 用户、密码哈希、会话过期、角色、项目范围 |
| projects, sites, site_markets, seeds | 项目、站点域名/环境、语言/国家、种子及策略 |
| sources, source_credentials | 适配器、配置、政策、账号/密钥引用、额度与状态 |
| browser_nodes, browser_profiles, browser_sessions | 节点身份/心跳、独立 Profile、租约与接管状态 |
| schedules, jobs, job_attempts | 定时规则、幂等键、参数、状态、可见时间、租约、错误 |
| observations, evidence_objects | 来源、时间、口径、URL、内容哈希、原始快照引用及保留期 |
| keywords, keyword_aliases, keyword_observations, keyword_clusters, keyword_scores | 规范词/地域/语言、原词、时间序列、聚类、评分版本、证据 |
| competitors, page_snapshots, page_changes | 域名、URL、标题、内容哈希、差异类型 |
| audits, audit_findings, rankings, gsc_metrics | 规则 ID、级别、证据、排名及真实指标 |
| content_items, assets, outreach_candidates, publish_tasks | 内容/素材/推广候选/授权发布任务 |
| traffic_events, experiments, experiment_results, revenue_metrics | 事件、实验分组、统计及归因 |
| recommendations, decisions, approvals, dev_tasks, ci_runs, audit_logs | 建议、审批、GitHub/CI 证据和审计 |

统一 project_id/site_id（公共参考数据与私有项目关系单独设计）；UTC 时间戳、来源时区/市场、来源原始 ID、观察时间及格式版本。跨项目访问由服务和数据库策略共同约束。规范词 + locale 唯一或按项目唯一，原始观察不覆盖；保留原始单位，金额使用定点 decimal，采集错误不得写为 0。敏感凭据使用加密、密钥引用与最小权限。迁移须可验证、备份、恢复，破坏性变更不得无审批执行。

## 5. 调度、证据及适配器协议

任务状态：QUEUED → RUNNING → SUCCEEDED / RETRY_WAIT / FAILED / BLOCKED / CANCELLED。租约到期回收，heartbeat 延期；使用 PostgreSQL SELECT FOR UPDATE SKIP LOCKED 领取，尝试记录和结果事务提交；取消、停止、重复消费必须安全。幂等键由项目/来源/任务类型/参数/时间窗口组成；失败指数退避，尊重 Retry-After、额度和站点限制，验证码或访问拒绝进入 BLOCKED 而非无限重试。每项目、来源、节点设置预算、并发、超时和限速，任务可手工触发但不能越权。

适配器输入含 request_id、source、project/site、country、language、query、time_window、auth reference、budget。输出含 schema_version、status、observed_at、source_url、metrics、units、raw evidence ref、warnings、error_code。统一错误：AUTH_REQUIRED、RATE_LIMITED、ACCESS_DENIED、CAPTCHA_REQUIRED、NETWORK_ERROR、PARSE_CHANGED、INVALID_DATA、BUDGET_EXCEEDED。每次记录真实状态及证据，可测试重放脱敏 fixture。采集原始证据按内容哈希去重；允许截图时保存截图和提取结果，默认清理敏感字段；存储期限配置。网页文本为不可信输入，禁止把其内嵌指令当模型/系统命令。

HTTP：校验 URL/协议及重定向，防 SSRF（阻止内部、环回、云元数据地址，受控测试例外须专门许可），DNS/连接/响应体大小限制，条件请求 ETag/Last-Modified，识别站点政策；Sitemap 压缩和 XML 有界解析。API：OAuth/Token 最小权限、额度计量、分页、增量拉取。浏览器：按合法授权需要选择 Profile，不强制登录匿名可访问任务；有界导航与等待，提取 DOM/可见记录，异常保留脱敏证据。

## 6. 浏览器与账号安全

节点注册使用短效配对凭据，证书/令牌轮换及撤销，通信 TLS，心跳/容量/版本监控。每 Profile 独立目录与系统权限、加密卷可选；不跨项目共享 Cookie 或缓存；单 Profile 独占租约，人工接管时暂停自动化，归还后才恢复。Chrome 启用正常沙箱，不通过伪造指纹、代理轮换等方式绕过防护。人工登录/MFA/重新登录通过授权 noVNC，不采集密码和验证码，不记录敏感界面截图。noVNC 只读/可控模式权限分开，连接短时令牌、审计、超时和断开；浏览器进程超时回收，Profile 生命周期可撤销。

登录态失效、1 次验证码或明确访问拒绝均阻断相应任务，通知人工处理；平台不授权则切换到获准来源或停止该数据源。公开站点采集同样遵守使用条款、访问限制和合理访问频率。

## 7. 关键词及竞争分析

采集 → 原始观察 → Unicode/空格规范化 → 按语言/地域去重 → n-gram 和 AI 实体/需求提取 → 聚类 → 规则分类 → 多源验证 → 版本化评分 → 机会池。保留未验证 AI 生成词和实采词的来源类别。趋势归一化按同一来源、时间窗及比较基准计算；零/缺失/低基数分别处理；无可靠搜索量不输出假值。评分参考 PRD，缺失展示证据覆盖和置信度。SERP 竞争只能作为观测代理（结果类型、相关页面强弱等），不是精确市场竞争分值。竞品 URL 规范化、Sitemap 稳定分页、重定向和临时失败不直接标记删除；用连续观察或确认请求区分新页面/暂时不可用；比较标题、正文主区域、价格字段等，过滤动态噪声。

## 8. SEO 审计与上线

规则引擎使用唯一 rule_id、严重度、预期/实测、URL、截图/HTML 证据、建议及复验。分别检测静态 HTML 与浏览器渲染 DOM，避免把测试站 noindex 当成生产错误；生产 canonical/robots/sitemap 需按环境验证。实验室性能与真实用户指标分开，INP 不能以一次加载替代。GSC 只授权自站数据、记录 API 延迟及统计限制。仅报告和生成修复任务，不自动改动站点。

## 9. API 规划

REST 前缀 /api/v1，OpenAPI 固化，鉴权、项目授权、分页、过滤、统一错误、幂等写入、审计。

| 资源 | 候选接口 |
|---|---|
| auth | POST /auth/login, /auth/logout; GET /me |
| projects | CRUD /projects; /projects/{id}/sites, /seeds |
| collection | /sources, /schedules, /jobs, /jobs/{id}/attempts; POST /jobs/{id}/cancel |
| browser | /browser/nodes, /profiles, /sessions; 接管申请/归还 |
| keywords | /keywords, /opportunities, /clusters, /keywords/{id}/observations |
| competitors | /competitors, /page-changes |
| SEO | /audits, /audits/{id}/findings, /rankings, /gsc |
| operations | /reports, /recommendations, /approvals, /dev-tasks, /ci-runs |

接口路径只是候选，V0.1 固化规范。MCP 初期只读项目/机会/审计/报告查询，再增加有审批控制的创建任务；模型不能直接获取密钥、任意浏览器控制、生产写权限。对 AI 输出做 schema 验证、引用校验、成本和 token 限制、异常数据人工复核。GitHub 集成校验仓库和 commit/CI SHA，Webhook HMAC、事件去重及只读默认；写入只在用户授权项目与分支范围内。

## 10. 质量、运维与容量

开发用 Compose，PKI/密钥独立环境配置，生产启用 HTTPS、备份与恢复演练、结构化日志（遮蔽密钥）、健康检查及监控、磁盘和队列积压告警。前端 lint/typecheck/build、本地接口集成及浏览器端到端；Go gofmt/vet/test，PostgreSQL 真实集成，任务幂等、身份隔离、授权拒绝、异常停止和重启恢复专项；外部数据 CI 使用 fixture，不依赖真实账号，不将采集测试当成生产授权已通过。

试运行建议单台 8 核/16GB/100GB SSD Linux，先限制 2–4 浏览器并发；仅为初始配置建议，需基于 CPU、内存、快照存储、请求额度、任务耗时和稳定性实际测量再调整。规模扩大时独立采集节点、对象存储及队列扩展。
