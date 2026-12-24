# 免费 Runner 开发规范

仅使用 GitHub 标准免费 Linux Runner（ubuntu-24.04）进行编译、测试、Compose 临时部署及产物打包。不使用付费 Runner，不部署生产。Runner 不保留登录 Profile，不作为长期采集服务器。A01 数据库仅验证容器及 SQL 连通性，业务数据库接入在后续阶段。

本地：复制 .env.example 为 .env，替换密码，运行 `docker compose up -d --build --wait`，访问 http://127.0.0.1:8088 。停止：`docker compose down`。CI 使用临时密码和临时卷。当前 npm 依赖固定直接版本，待 CI 验证后生成并提交 lockfile。
