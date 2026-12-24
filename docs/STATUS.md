# 项目状态与交接

更新：2026-12-24

- 仓库 trade3403/SEO；main 未合并研发代码。
- A01 已通过：Commit ae52bf9fae28f93753df0a73a01e8bc83e570c15，PR #1（未合并）。
- Push CI [51591422187](https://github.com/trade3403/SEO/actions/runs/51591422187)：backend 159457462269、frontend 159457462676、compose 159457462843 均 success。
- PR CI [51591439490](https://github.com/trade3403/SEO/actions/runs/51591439490)：backend 159457520584、frontend 159457520430、compose 159457520048 均 success。
- A02 当前研发分支 feat/v0.1-a02-auth，基于已通过的 A01；认证代码候选，等待 CI，不标为成功。
- A02 待验收：CLI 一次性初始化、PostgreSQL 持久化、bcrypt、opaque Bearer token 哈希及过期/注销、全局管理员/项目成员授权、登录前端、真实 Compose auth smoke。
- A03 需在 A02 CI 成功后才开始：项目/站点/种子词 CRUD、真实项目外键和业务访问控制。A02 project_key 仅预留授权命名空间，尚未创建实际项目。
- 仍待补齐：依赖锁文件（go.sum 与 npm lockfile）；外部数据源授权、容量验证；生产不部署。

## 交接 Prompt
接管 trade3403/SEO，账户 trade3403，读取 README、AGENTS.md 和 docs。检查 feat/v0.1-a02-auth 最新 HEAD、PR 和 Push/PR CI Job；若失败修复，若运行中勿重复，若成功登记实际 CI 再继续 A03。React + Ant Design、Go、PostgreSQL；仅免费标准 Linux Runner，禁止合并 main、生产部署或购买服务。每阶段通过 CI 后记录证据。
