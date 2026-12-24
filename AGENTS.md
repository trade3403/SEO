# SEO 项目研发规范

- 本项目仅限 trade3403/SEO，默认使用 trade3403 GitHub 账户；每次调用接口获取当前有效连接，授权错误主动刷新重试。
- 进入研发先读 README.md、docs/PRODUCT_REQUIREMENTS.md、docs/TECH_ARCHITECTURE.md、docs/ROADMAP.md、docs/STATUS.md，核对当前分支、最新 Commit、CI Run ID、Job 和实际结果。
- 管理后台固定 React + TypeScript + Ant Design + Pro Components，不引入 Vue；后端 Go + PostgreSQL；采集引擎优先 API/HTTP，获准动态页面采用 Chrome/Chromium + Playwright。
- 采用小步 CL、独立研发分支及 CI 验收。正在执行的任务不重复提交；CI 失败分析修复并重新测试；CI 成功核实对应 commit 与真实结果才更新 STATUS/验收记录并推进当前路线。未运行不得标记通过。
- 禁止虚报研发进度、CI、性能、采集和关键词指标，不把 fixture 或 AI 推测当真实数据。保存可核验来源、时间、单位、口径及缺失状态。
- 不修改其他项目或研发线路，不在未授权情况下写入外部站点、自动合并、生产部署或购买服务；优先免费开源组件和免费 Runner，付费依赖需批准。
- 采集尊重授权、平台条款、合理访问频率与访问限制；验证码/登录失败/明确拒绝时暂停并通知人工，不规避；保护凭据、个人数据、Profile，确保项目权限隔离。
- 测试必须含失败路径、并发/幂等、授权隔离、真实数据库集成及必要端到端；外部凭据不得入库，CI 使用脱敏 fixture。
- 每阶段更新文档，记录已通过的 commit、CI Run、Job、测试结果、下一步及风险；失败任务不写为成功。上下文不足时生成交接 Prompt。
- 所有研发阶段完成且验收后停止，不自行扩大范围。

- 云端研发仅使用 GitHub 标准免费 Linux Runner；CI 临时部署、测试及打包，不作为持久服务，不购买 Runner 或部署生产。
