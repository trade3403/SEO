# 项目状态与交接

更新：2026-12-24（规划基线）

- 仓库：trade3403/SEO，默认分支 main。
- 当前阶段：文档初始化；V0.1 尚未开始。
- 当前研发分支：待开始 A01 时建立独立分支。
- 已完成：产品需求、技术架构、阶段路线与研发规范的规划；无功能实现。
- 代码 CI：尚未建立、尚未运行，不存在成功测试结果。
- 下一任务：V0.1 A01 工程骨架，按照 [研发路线](ROADMAP.md) 的验收要求推进。
- 待验证：外部平台 API 资格、授权、采集限制与成本；BrowseAI 可复用能力；服务器资源和实际并发；自站正式域名及 GSC 授权。
- 决策：管理端 React + TypeScript + Ant Design + Pro Components，后端 Go、PostgreSQL，浏览器 Chrome/Chromium + Playwright + noVNC，开始采用模块化单体及独立 Worker。

## 交接 Prompt

接管 trade3403/SEO（GitHub 账户 trade3403）。阅读 README、AGENTS.md 及 docs/ 下文档，检查最新分支、Commit 和 CI 真实状态，按 ROADMAP 当前阶段开展研发；先解决失败或在途任务再推进，CI 成功才写入 STATUS 和验收记录。前端 React + Ant Design，不使用 Vue；多站点自托管；采集官方 API 优先，浏览器仅在合法授权和允许的场景使用；不得绕过访问限制，不擅自发布生产、购买付费服务、修改其他仓库。A01 从工程骨架开始，按实际证据记录结果。全部阶段完成即停止。
