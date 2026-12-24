# 免费 Runner 开发规范

仅使用 GitHub 标准免费 Linux Runner（ubuntu-24.04）进行编译、测试、Compose 临时部署及产物打包。不使用付费 Runner，不部署生产。Runner 不保留登录 Profile，不作为长期采集服务器。A01 数据库仅验证容器及 SQL 连通性，业务数据库接入在后续阶段。

本地：复制 .env.example 为 .env，替换密码，运行 `docker compose up -d --build --wait`，访问 http://127.0.0.1:8088 。停止：`docker compose down`。CI 使用临时密码和临时卷。当前 npm 依赖固定直接版本，待 CI 验证后生成并提交 lockfile。

## A02 认证候选（待 CI 验收）

本地开发 Compose 启动后，在可信终端执行 `docker compose exec api seo init-admin admin`（标准输入直到 EOF；建议使用不显示密码的 shell read 并通过管道传入，例如 Bash: `read -rs PW; printf '%s\\n' "$PW" | docker compose exec -T api seo init-admin admin; unset PW`）。密码 12–72 字节；仅数据库为空时允许初始化，无默认管理员/密码。不要把密码写入 shell 命令行或 Git。登录 UI 在 localhost:8088。HTTP API 采用 Authorization: Bearer，随机 32 字节会话仅保存 SHA-256 摘要，8 小时过期；浏览器 token 仅内存，刷新需重新登录，不使用 cookie 或 localStorage；生产必须 TLS，Compose 开发仅绑定回环，数据库内部明文连接仅本地模式。

API: POST /api/v1/auth/login、POST /api/v1/auth/logout、GET /api/v1/me；管理员 POST /api/v1/admin/users（只创建 member）、POST /api/v1/admin/project-memberships；GET /api/v1/projects/{project}/access 校验授权命名空间。实际项目和业务资源 API 在 A03 实现；成员授权仅支持 viewer/operator/developer，不得提升为全局 admin。当前未提供成员管理 UI、密码重置或账号停用 API。CI 运行 scripts/auth_smoke.py；go.sum 由 go mod tidy 生成并上传，后续固定提交。生产安全加固还需分布式限流、成员撤销接口、迁移版本管理及 TLS 配置验收。
