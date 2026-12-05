# WardPanel 安全验收矩阵（开发门禁）
状态更新基准：2026-12-05，commit a85bd463bab9c891df889d41ae34797f8ecf5193 / CI 47470203221。
PASS 表示指定有限检查有证据，PENDING 表示已实现测试但未收到成功证据，BLOCKED 表示未实现或缺少环境/审查。单个检查通过不等于对应 SEC 全量通过。每次更新须绑定真实 commit/run/job、日志/制品、环境及范围；失败保留历史。
| 门禁 | 检查 | 状态 | 证据/缺口 |
|---|---|---|---|
| A0 | 产品方向与自主许可 | PASS | 用户确认 MIT、全 Go、React+Ant Design、全自研功能免费 |
| A0 | 竞品调用链、安全公告、专业安全项目 | BLOCKED | 已有抽样和许可登记；完整研究未完成 |
| A0 | 第三方实际分发物、许可证全文 | BLOCKED | 118 项 lock 及 SBOM、初步许可证元数据审核，仍缺全文与分发合规 |
| A1 | Go 格式/vet/race/build | PASS | 47458725865 / 145478646347 |
| A1 | 固定 lock、npm ci、高危审计门禁 | PASS | 47458725865 / 145478646035；不证明不存在未知漏洞 |
| A1 | 真实浏览器与后端 HTTP 联调 | PASS | 同一 Web job，12 条 BROWSER_PASS |
| A1 | HTTP 路由拒绝与 fuzz | PASS | 同一 Go job，631089 次执行，15s；开发健康接口有限范围 |
| A1/SEC-01 | 真实 root 拒绝与动态用户进程隔离 | PASS | 47460984321 / 145486184212，ROOT_EXECUTION_REFUSED、UID/GID 63903 |
| A1/SEC-01 | 真实进程 cap/NNP、合成文件和 socket 限制 | PASS | 同上，五组 cap=0、NoNewPrivs=1、ISOLATION_FIXTURE_PASS；不包含未来 authz/exec |
| A1/SEC-10 | 回环地址与停止后监听检查 | PASS | 同上，LINUX_ISOLATION_PASS；公网 TLS、限流、SSRF、出站控制未实现 |
| A1 | 供应链：二进制 ELF/哈希/构建信息 | PASS | 同上，制品 15905619266；尚未证明完全可重复构建或签名 |
| A1 | Gitleaks / gosec / govulncheck | PASS | 47462169128 / 145490105210，15 commits，no leaks found，GOSEC_PASS，No vulnerabilities found，artifact 15908141202 |
| A1 | 前端危险 API 静态限制与本地预览 CSP | PASS | 47464154362 / 145496661317，FRONTEND_POLICY_PASS、PREVIEW_SECURITY_HEADERS_PASS、真实浏览器通过 |
| A1 | Workflow actionlint 和固定 CI 权限策略 | PASS | 47464154362 / 145496661649，3 组回归、WORKFLOW_POLICY_PASS、17 commits 扫描无泄漏 |
| A0/A1 | 已安装依赖许可文本归档 | PASS | 47464154362 / 145496661317，93 安装、25 可选未安装、4 根文本缺失；artifact 15908543355；非合规批准 |
| A1 | 同一 runner 重复构建及实际 bundle 模块库存 | PASS | 47465395153 / 145500788947、145500788956，GO/WEB_REPEAT_BUILD_IDENTICAL，3 文件、35 包、0 未识别路径；非跨环境复现 |
| A0/A1 | 精确 npm 发布元数据与候选 NOTICE | PASS | 47466347837 / 145504009559，35 包、2 精确匹配、2 候选、0 缺口；仅候选范围 |
| A0/A1 | 固定上游许可证据、禁止未识别模块及候选缺失 | PASS | 47467347618 / 145507317426，35 包、0 缺口、2 精确匹配，artifact 15909949059 |
| A1 | 两台独立 hosted VM 同提交构建一致性 | PASS | 47468352258 / 145510994501，INDEPENDENT_BUILD_PASS，artifact 15910715775；同系统/工具链 |
| A0/A1 | 入库上游许可原文哈希比对 | PASS | 47468352258 / 145510617578，35 包、0 缺口、2 固定来源，artifact 15910387450 |
| A1/SEC-07 | 真实进程崩溃、自动恢复及端口冲突 | PASS | 47469255754 / 145513577021，PID 3833→3906、restarts=1、CRASH_RECOVERY_PASS、artifact 15910996723；仅无状态服务 |
| A0/A1 | 两项原生构建工具 registry 与候选分发边界 | PASS | 47470203221 / 145516664342，2 精确匹配、3 文件、35 映射包、0 原生映射，artifact 15911570689；npm gitHead 缺失 |
| A0/A1 | 两项原生绑定上游发布制品来源比对 | PASS | Rolldown 45825252110 / 7b6091df36258c6c908243ec15549872275e4413，实际下载 15120253102、15119244325，ZIP 与 GitHub digest 一致，内部二进制与 47470203221 安装哈希一致；见 docs/evidence/rolldown-v1.3.4-binary-origin.json |
| A1 | 原生绑定固定二进制哈希回归门禁 | PENDING | 第十四批；不依赖上游历史制品有效期 |
| A0/A1 | Go 工具链许可证据归档 | PASS | 47470203221 / 145517029453，artifact 15911118061，实际读取 LICENSE、PATENTS |
| A0/A1 | 四项许可文本缺失处理 | BLOCKED | 2 个运行时包原文齐，2 个 Rolldown dev 平台包与固定发布流水线制品匹配且上游 LICENSE/THIRD-PARTY-LICENSE 已入库；原生传递许可完整性、最终分发物人工审核仍未完成 |
| A1 | 完整安全扫描与独立审核 | BLOCKED | 扫描工具覆盖有限；前端 SAST、CI/工具链全面审查及独立审核仍待完成 |
| SEC-01/02/03/07 | 独立授权、特权动作、失陷与事务恢复 | BLOCKED | A2 尚未启动 |
| SEC-08 | 认证/凭据/会话/CSRF | BLOCKED | A3 尚未启动 |
| SEC-04/05 | 文件与站点隔离 | BLOCKED | A4 尚未启动 |
| SEC-06 | 签名更新及恢复 | BLOCKED | A6 尚未启动 |
| SEC-09/10 | 离线备份恢复及网络防护 | BLOCKED | A7 尚未启动 |
| SEC-11 | 容器/插件边界 | BLOCKED | A8 尚未启动 |
| SEC-12 | 多节点/AI 权限 | BLOCKED | A10/A11 尚未启动 |
| Release | 生产安装、升级、卸载、灾难恢复、独立安全审计 | BLOCKED | A9 发行前全量证据；禁止生产部署 |

第五批后续：先核实真实 linux-isolation 结果；失败修正重测，不重复运行中任务。随后补齐 A0 研究与许可证、secret/SAST/Go 漏洞门禁，评估正式 A1 放行。任何后续放行需符合 README A0–A11 的约束，不因 CI 绿色跳过未完成门禁。
