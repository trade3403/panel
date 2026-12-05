# WardPanel（栈盾面板）— 安全优先服务器管理平台

**研发方案 v0.1 / 2026-12-05 / 待业主确认（DRAFT）**

品牌名称 WardPanel 已由业主确认；中文名称暂采用栈盾面板，品牌口号建议 Free · Open · Secure（免费、开放、安全）。正式发行前须完成商标、域名及同名项目冲突核查。仓库地址保持不变，不代表已注册商标或域名。

本仓库 trade3403/panel 是 WardPanel 自主研发项目，不是任何参考面板的 fork。业主已于 2026-12-05 确认启动研发；仅允许 WardPanel 独立研发与隔离测试，未批准生产部署或修改其他仓库。本文的技术选型、范围、验收指标均为提案，不代表已实现或通过测试。

## 1. 产品目标与范围

建设采用 MIT 许可证、全功能免费的、可私有部署、离线运行、默认安全的 Linux 管理面板，质量目标为生产级。项目不设收费专业版或企业版，不设功能解锁、订阅或商业许可证校验。基础能力覆盖网站、运行环境、文件、数据库、证书、容器、计划任务、应用管理、监控、备份；核心差异是最小权限、可审计的变更、失败可恢复、网站之间的隔离，以及供应链可信。禁止声称绝对安全或未经测量地宣称超越竞品。

首版建议 Ubuntu 24.04 LTS amd64、单机、Nginx、静态网站/反向代理/PHP、系统包管理、SQLite；Docker 在独立安全阶段引入，ARM64、Debian/Rocky、多节点和 AI 后续扩展。默认仅回环或明确指定管理网监听，初次通过管理员可信本地通道配置 HTTPS；不强制依赖云端、商业授权或外部 AI。兼容性以真实虚拟机矩阵为准。

## 2. A0 开源研究记录（已完成初步抽样，非全面审计）

2026-12-05 通过 GitHub API 获取以下六个仓库的分支头、根目录、递归树以及指定源码片段。许可证列为 GitHub 识别的 SPDX 元数据，尚未逐文件核验 LICENSE、NOTICE、依赖和素材。以下链接固定到研究时的提交，而不是浮动分支。仅研究，不执行上游脚本、不写入上游、不引入上游代码。

| 项目/许可证 | 实际阅读文件与范围 | 观察到的优点 | 我们的独立设计与待验证问题 |
|---|---|---|---|
| AcePanel / BSD-3-Clause | [must_login.go L1-140](https://github.com/acepanel/panel/blob/6607f8d6f2c56a736eeeacdd93821f3f761c5dba/internal/middleware/must_login.go#L1-L140)、[website_rebuild.go L1-150](https://github.com/acepanel/panel/blob/6607f8d6f2c56a736eeeacdd93821f3f761c5dba/internal/data/website_rebuild.go#L1-L150) | 会话/API 认证分流、签名请求体大小限制、站点配置及数据库状态留底，失败恢复配置并重载 | 全路由默认拒绝；事务日志持久化、重启续跑、版本比较和健康探测；不能只依赖进程内回滚 |
| ZensPanel / MIT | [agent/server.go L1-160](https://github.com/teknik-github/zenspanel/blob/eb802cc1d21e505b0b88ca174087cf34a6de75c5/agent/server.go#L1-L160)、[agent/safe/safe.go L1-150](https://github.com/teknik-github/zenspanel/blob/eb802cc1d21e505b0b88ca174087cf34a6de75c5/agent/safe/safe.go#L1-L150)、[cmd/agent/main.go L1-90](https://github.com/teknik-github/zenspanel/blob/eb802cc1d21e505b0b88ca174087cf34a6de75c5/cmd/agent/main.go#L1-L90)、[filemanager.go L1-100](https://github.com/teknik-github/zenspanel/blob/eb802cc1d21e505b0b88ca174087cf34a6de75c5/agent/filemanager/filemanager.go#L1-L100) | 普通权限 API 与 root Agent 使用 Unix socket，方法注册和 Agent 侧参数校验；文件读写大小限制 | 不能把 socket 权限等同操作授权；增加对端凭据、独立授权、请求限额、防重放；目录描述符约束文件操作，避免仅做字符串路径检查；独立密钥和标准 KDF，拒绝复用 JWT 密钥 |
| ServerKit / MIT | [rbac.py L1-130](https://github.com/jhd3197/ServerKit/blob/8a6da421e415305b1302215ca80f30355ac1a6aa/backend/app/middleware/rbac.py#L1-L130)、[backup_verify_service.py L1-130](https://github.com/jhd3197/ServerKit/blob/8a6da421e415305b1302215ca80f30355ac1a6aa/backend/app/services/backup_verify_service.py#L1-L130) | 角色装饰器、停用账户拒绝、授权扫描测试标记；备份清单、SHA-256 及恢复演练分级思想 | 角色+资源+节点+动作授权；全路由拒绝测试；独立可信清单、不可变备份、恢复证据，校验成功不等于恢复成功 |
| 1Panel / GPL-3.0 | [app_install.go L1-100](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/agent/app/api/v2/app_install.go#L1-L100)、[file.go L1-100](https://github.com/1Panel-dev/1Panel/blob/283ce138757092ef1a7688589010d1a45e8dba84/agent/app/api/v2/file.go#L1-L100) | 应用安装状态查询的 DTO 校验及服务分层；分片上传状态、互斥、超时管理 | 独立设计安装状态机、文件流式传输、配额和断点续传；GPL 源码只作为研究资料，不复制、移植或链接到拟闭源核心；尚未审核实际鉴权中间件 |
| mdserver-web / Apache-2.0 | [plugins/apache/install.sh L1-100](https://github.com/midoks/mdserver-web/blob/5b641b908c45425924e49acb9b62ff95381e92fc/plugins/apache/install.sh#L1-L100)、[panel_task.py L1-100](https://github.com/midoks/mdserver-web/blob/5b641b908c45425924e49acb9b62ff95381e92fc/panel_task.py#L1-L100) | 软件按版本组织安装脚本；任务队列和日志；下载后部分命令使用参数数组 | 用签名声明式软件清单替代通用 shell 插件；资源锁、版本钉扎、依赖检测、事务恢复；按站点独立 UID 而非共享执行账户 |
| Coolify / Apache-2.0 | [ApplicationDeploymentJob.php L1-140](https://github.com/coollabsio/coolify/blob/7fa9d342e62733461726c49abb12b5635c7f477a/app/Jobs/ApplicationDeploymentJob.php#L1-L140)、[restore-backup-vm.sh L1-100](https://github.com/coollabsio/coolify/blob/7fa9d342e62733461726c49abb12b5635c7f477a/scripts/restore-backup-vm.sh#L1-L100) | 加密部署任务接口、配置快照/扫描相关依赖、SSH 主机密钥变更提示；离线 KVM 恢复演练思路 | 部署凭据短期授权、固定主机密钥、独立构建沙箱、签名制品；恢复 VM 无外网、禁计划任务；不沿用示例脚本关闭 SSH 主机校验的做法 |

研究限制：以上为 14 个文件的指定范围抽样阅读（另有 mdserver-web 的 nginx 安装文件请求 404，已改读 Apache），不是对六个项目的全面审计，未运行、未进行漏洞复现，未核验完整调用链。观察不等于漏洞结论。后续 A0 补齐路由/服务/执行器/安装脚本/安全公告、依赖及许可证全文，记录覆盖率、调用链、证据与未决项。其他竞品如宝塔、aaPanel、Cockpit 未在本轮源码抽样，不能把此前讨论当作审计结论。

## 3. 许可证与自主知识产权

优先独立编写核心；MIT/BSD/Apache 组件允许的范围内复用，保留版权、许可、NOTICE、修改标记等适用义务，专利和商标另行审查。GPL/自定义许可面板仅提取公开功能需求、独立实现，不导入其实现或资源。建立 docs/third-party-register.md，登记 URL、commit、SPDX、依赖、文件范围、使用方式、审查状态、NOTICE 与批准人；任何复制或引入依赖前必须核验许可证全文及传递依赖。项目自身代码采用 MIT 许可证（业主已确认，见根目录 LICENSE）。全部自研面板功能免费，允许用户个人或商业使用、修改、分发并遵守 MIT 许可义务。优先 MIT 依赖，可使用经审查兼容的 BSD/Apache 等宽松许可组件；第三方组件保留各自许可证，不将其统一重许可为 MIT。依赖、系统软件与外部服务的费用和许可由各自提供方决定。2026-12-05 业主已公开仓库（GitHub API 确认 public）；正式生产发行仍需完整安全验收。本文不作法律担保。

## 4. 安全威胁模型与强制边界

资产：宿主机控制权、站点/数据库、管理员会话、证书私钥、备份、节点身份、签名密钥、审计记录。对手：匿名网络访问者、被盗管理员会话、失陷的 Web API 进程、恶意站点/租户、被篡改的供应链、恶意插件/构建、失陷的远程节点。可信计算基包括 Linux 内核、受控特权执行器、独立授权服务和发布根密钥；宿主 root/内核已失陷不承诺本机隔离或日志完整性，需要异地证据和重建。

| ID | 安全需求 | 验收 |
|---|---|---|
| SEC-01 | API 无 root、无 docker.sock、无 sudo、无发布私钥 | 真实 VM 检查 UID、capabilities、socket、文件权限；模拟 API 失陷不能直接调用未授权特权动作 |
| SEC-02 | 默认拒绝，资源级 RBAC/ABAC；高危动作独立审批 | 枚举全部路由；匿名/跨资源/停用账户/过期授权/重复授权全部拒绝 |
| SEC-03 | 特权接口固定动作和严格 schema；无通用 shell、无用户自定义执行路径 | 未登记动作、未知字段、超限请求、非法参数、重放、并发冲突全部拒绝 |
| SEC-04 | 文件限定站点根目录，按资源身份运行 | 路径穿越、父级/末级符号链接、并发替换、硬链接策略、归档路径/解压配额测试 |
| SEC-05 | 站点独立 UID/GID、PHP-FPM pool、目录权限、资源配额 | A 站点进程不能读取/修改 B 站点或面板密钥；测试数据库与网络边界 |
| SEC-06 | 可信安装/升级，禁止未经验证的远程脚本 | 篡改、错误签名、过期元数据、版本降级、未登记来源拒绝；离线验签 |
| SEC-07 | 事务和故障恢复 | 每阶段注入失败、进程终止、重启、磁盘满、服务重载失败；收敛到旧或新已验证状态，否则明确阻断并告警 |
| SEC-08 | 认证与凭据 | Passkey/TOTP、强密码哈希、短期会话、CSRF、登录限流、密钥轮换、会话撤销、日志脱敏 |
| SEC-09 | 备份与证据 | 加密、独立存储账户、不可变策略；真实离线恢复演练，校验数据库及网站；审计远程锚定 |
| SEC-10 | 网络安全与拒绝服务 | 默认无公网管理监听；可信代理配置、请求/连接/任务限额、SSRF 和出站策略测试 |
| SEC-11 | 容器与插件 | 禁止业务容器 privileged、宿主根目录/敏感 socket 挂载；镜像签名/固定 digest；插件权限清单、独立 UID/沙箱 |
| SEC-12 | 多节点与 AI | 节点独立身份、mTLS、撤销、防重放；AI 默认只读，提示词/日志不可信，高危操作人工确认，不向 AI 暴露秘密 |

## 5. 架构（拟议）

```text
管理员浏览器 (HTTPS, MFA)
      |
panel-api (Go, 普通 UID, Web/API/任务编排)
      | 读取资源、提出变更意图；不持有签名能力
      v
panel-authz (独立 UID/进程, 策略/审批/签发短期操作许可)
      | 绑定 actor、node、resource、action、参数哈希、
      | policy_version、nonce、expires、expected_revision
      v
本地 Unix socket / peer credential / 有界协议
      |
panel-exec (小型特权 broker, 独立验签与资源校验)
      +-- site worker (站点 UID)
      +-- config worker (限定配置目录)
      +-- package worker (特权且受信的软件包管理)
      +-- network worker (限定网络操作)
      +-- backup worker (独立凭据)
      |
真实宿主机 + 独立审计存储
```

授权服务独立维护策略和批准凭据；不能仅依据 API 传来的 user_id 自行签发授权，高风险动作须由用户通过绑定具体操作摘要的可信确认通道批准。API 失陷的残余风险需测试并记录。执行器校验对端 UID/GID、动作/参数/目标、有效期、一次性 nonce、资源版本和签名；使用持久重放记录与事务幂等键。授权密钥不得由 API 读取或任意调用。将高危功能与常规功能按进程/权限拆分，systemd sandbox、capability bounding set、NoNewPrivileges、文件系统/网络限制按模块设置并实测；安装服务不可能做到所有操作均无特权，须作为专门信任边界。

已确认语言架构：所有自主研发的后端、授权服务、特权执行器、安全核心及 Agent 统一采用 Go，不引入 Rust 或 Python 作为自研后端运行时；保持独立进程、独立权限和安全边界，不因语言统一而合并为 root 单体。第三方系统工具及应用运行环境不受自研语言限制。候选栈：Go 后端、React + Ant Design + TypeScript 前端、SQLite（单机 WAL，备份一致性）、PostgreSQL（未来集群）。Linux 原生 systemd、Nginx、PHP-FPM、nftables；证书 ACME 客户端；容器 Docker/Podman 适配器后续选型。候选依赖须完成许可证、维护状态和漏洞审查，版本在实现时钉扎。文件操作优先使用 Linux openat2 的目录约束或可证明等效实现；以文件描述符完成读写和原子替换，不能先检查路径再无约束重新打开；不支持安全机制时拒绝高风险功能。站点资源限制、AppArmor、cgroup v2 等需验证内核支持。

### 5.0 Go 安全核心实施规范（语言已确认）

采用 Go 独立可执行程序实现 panel-api、panel-authz、panel-exec，后续 Agent 同样采用 Go。共享版本化的协议类型与校验规范，但签名密钥、进程身份、权限策略和执行状态按信任边界隔离。特权核心优先纯 Go，限制并审查 unsafe/cgo 及系统调用封装；使用显式上下文、超时、资源上限和同步机制，关键路径实施竞态检测、模糊测试、故障注入、依赖漏洞扫描及真实 Linux 权限测试。禁止通用 Shell/RPC 命令执行；Linux 强制访问控制与独立授权仍为安全保障。Go 版本及依赖版本在 A1 根据官方支持、安全修复和兼容性核验后锁定。语言选择不代表任何安全指标已通过。

### 5.1 前端技术与安全规范（前端框架已确认）

React + Ant Design + TypeScript；建议 Vite、React Router，按模块组织页面和 API 客户端。界面采用中文企业级运维控制台风格，统一布局、表格、表单、状态、错误提示与高危操作确认。具体依赖版本待 A1 核验兼容性、许可证及漏洞后锁定。前端权限显示仅用于交互，所有权限必须由后端及独立授权服务校验；会话凭据优先使用 HttpOnly/Secure/SameSite Cookie，配合 CSRF 防护；禁止在 localStorage 保存长期令牌，禁止未经净化的 HTML 渲染；实施 CSP、敏感字段遮蔽、操作摘要确认、前端类型检查、组件测试和关键流程 E2E。此处仅更新技术方案，不引入依赖或业务代码。

## 6. 变更事务、备份与供应链

任务状态：REQUESTED → AUTHORIZED → PRECHECK → PREPARED → APPLYING → VERIFYING → COMMITTED；失败进入 ROLLING_BACK → ROLLED_BACK 或 NEEDS_INTERVENTION。取消仅在安全边界允许。每个任务保存操作摘要、资源锁、幂等键、前后版本、步骤日志、快照引用、审计 ID。配置变更先暂存，校验语法（如 nginx -t），原子替换、重载、实际健康检查；失败补偿。重启由持久日志恢复，避免重复副作用。软件包/外部数据库不可逆操作必须明确标记、备份及人工批准，不宣称任意操作都可回滚。

备份状态区分 CREATED、HASH_VERIFIED、RESTORE_VERIFIED；加密备份、独立密钥/账户、不可变存储、签名清单；恢复在隔离 VM 执行，关闭出网、通知与计划任务，验证应用、数据库、权限和密钥。RPO/RTO 目标待用户确认，按实际演练报告。

更新采用受信签名元数据、哈希及版本钉扎、过期检查、抗回滚/冻结机制（参考 TUF：https://theupdateframework.io/）；发布根密钥离线保护，签名与 CI 分权；SBOM、来源证明、构建哈希、漏洞扫描、发布签名。禁止 curl | sh、关闭 TLS 验证、执行未签名第三方插件。系统发行版包使用受信仓库签名；应用商店声明式白名单动作，不允许上传任意 root 脚本。

## 7. API、数据模型和目录结构（草案）

API /api/v1，OpenAPI 合约；统一错误码、请求 ID、分页、幂等键、审计关联；所有写操作资源授权。候选接口：GET /sites、POST /sites、POST /operations/plan、POST /operations/{id}/approve、GET /operations/{id}、GET /audit/events、POST /backups/{id}/restore-plan。审批不是普通 API 自动代办，敏感参数必须被许可签名覆盖；默认拒绝未登记接口。

数据表：users、auth_credentials、sessions、roles、role_bindings、resources、nodes、sites、db_instances、secret_refs、operations、operation_steps、approval_requests、nonce_ledger、resource_revisions、audit_events、backup_artifacts、restore_drills、package_manifests、release_metadata。秘密与普通配置分离，独立密钥文件/密钥服务，默认不落明文日志；外键、唯一约束和事务迁移；恢复/升级失败有人工处置手册。

目录建议：cmd/panel-api、cmd/panel-authz、cmd/panel-exec、internal/{auth,policy,ops,resources,site,files,packages,backup,audit}、web/、api/、migrations/、deploy/systemd/、tests/{unit,integration,security,e2e}、docs/、.github/workflows/。不在首版引入微服务集群和复杂编排；本地进程隔离不等于分布式架构。

## 8. 功能边界和分阶段开发

| 阶段 | 交付 | 放行条件 |
|---|---|---|
| A0 | 研究补全、许可证登记、威胁建模、架构 ADR | 业主批准本文；完整安全与研究计划 |
| A1 | 仓库骨架、可重复构建、CI、安全测试环境 | 普通权限运行、无密钥入库、真实证据 |
| A2 | 独立授权、特权 broker、任务事务及审计 | SEC-01/02/03/07 安全负向测试 |
| A3 | 登录、MFA、会话、角色资源、仪表盘 | SEC-08；全路由授权矩阵 |
| A4 | 安全文件管理、站点 UID、配额 | SEC-04/05；并发/恶意归档测试 |
| A5 | Nginx、静态站点、代理、PHP、证书 | 语法/健康检查、回滚、站点隔离、SSRF |
| A6 | 数据库、运行环境、软件包、更新 | SEC-06；签名、失败恢复、数据库最小授权 |
| A7 | 备份、恢复演练、安全中心、网络防护 | SEC-09/10；真实离线恢复 |
| A8 | Docker/应用商店、定时任务 | SEC-11；禁止危险容器配置，限定任务身份 |
| A9 | V1.0 发布候选、安装/升级/卸载、文档 | 全量安全门禁、独立审计、灾难恢复 |
| A10 | 多系统、多节点、GitHub 部署 | 节点身份、撤销、失联和故障隔离 |
| A11 | AI/MCP、团队协作与企业级免费运维功能 | SEC-12；明确人工审批、租户隔离 |

先建立安全核心再增加传统面板功能；V1.0 不开放任意 Web SSH/root 终端。未来终端作为独立高风险特性评审。多节点、内网穿透、其他项目集成均不在当前授权范围。

## 9. CI 与发布验收（尚未实施）

每次提交要求：格式/静态检查、Go 单元/竞态测试、前端检查、API 合约、依赖与许可证检查、密钥检测、SAST、SBOM；关键解析器/路径/协议 fuzz；安全矩阵和真实 Linux VM E2E。真实环境必须隔离，测试账号与生产密钥分开，不能在办公机或生产宿主运行危险安装/破坏性测试。优先免费 GitHub hosted runner；需要 systemd/内核/重启/故障注入时使用明确授权的隔离 VM 或专用 runner，无法验证则标记 BLOCKED，不以 mock 替代实际通过。

验收提案：100% 已登记写路由有授权测试；全部 P0 安全负向用例通过；所有必测事务故障点有恢复证据；无未处置的可利用严重/高危漏洞；每个发布有真实安装、升级、卸载和恢复报告。性能/RPO/RTO 数值在基线测试后设定，不编造。保存 commit SHA、CI Run ID、job 结论、测试统计、日志/制品哈希、环境和未测项。CI 成功后分析再进入下一阶段；失败先修复重测；运行中不重复提交。禁止未审批上线。参考 OWASP ASVS：https://owasp.org/www-project-application-security-verification-standard/，具体版本与条目在 A0 核验。

## 10. 待确认决策

- [x] 产品英文名称 WardPanel（业主已确认）。

- [ ] 产品优先安全隔离、可信更新和灾难恢复，功能数量次之。
- [x] 自研后端及安全核心全部采用 Go（业主已指定），包括独立授权、特权执行器及 Agent；不引入 Rust/Python 自研后端。
- [x] 项目采用 MIT 许可证、全部自研功能免费（业主已指定）；不设计商业授权、订阅或收费版。
- [ ] 自主研发，不 fork 面板；优先 MIT，兼容 BSD/Apache 等宽松许可证的依赖须逐项审查。
- [x] 前端采用 React + Ant Design + TypeScript（业主已指定）。
- [ ] V1 首发 Ubuntu 24.04 LTS amd64 单机，默认不公网暴露；扩展系统后置。
- [ ] 独立授权与特权 broker；不开任意 root Web 终端和任意 root 插件。
- [x] 启动研发（业主已确认）；按 A0–A11 分阶段，所有 P0 有实测安全证据后才允许发布。
- [x] 业主已确认启动 A0/A1 研发；仅修改本项目，不提前生产部署。

本次状态：六个外部项目、14 个文件片段的初步阅读，方案待确认。未编译、未运行上游、未测试本项目、未作安全性认证。文档之外无业务代码。

## 11. 研发启动记录（2026-12-05）

产品策略：MIT、自部署全功能免费；未来可通过自愿选择的第三方云服务、域名、CDN、存储、人工技术支持、托管服务等获得生态收益，不设核心功能付费解锁、不强制绑定供应商、不出售服务器数据。任何合作需另行审核与确认，当前不接入商业服务。

首批交付见 [A0/A1 工作记录](docs/A0-A1-FOUNDATION.md) 和 [第三方登记](docs/third-party-register.md)。A0 深入研究仍未全部完成；本批仅允许无特权基础工程及 CI 准备，不开放系统管理操作，不能将其视为 A0 完整安全审计或 A1 全量验收。生产部署禁止。

### A1 第二批：前端预备工程

[第二批记录](docs/A1-BATCH2.md)。首批 CI 47453847091 已全部通过。本批仅新增双语只读控制台与健康检查联动；没有认证、业务管理或特权服务。A0/A1 安全门禁保持未完成，禁止生产使用。仓库公开后仅使用 GitHub 标准托管 Runner，不在 public PR 上执行自托管 Runner。

### A1 第三批：依赖证据与浏览器验收

详见 [A1 第三批记录](docs/A1-BATCH3.md)。前批 CI 47455169950 的两项任务均成功。暂由固定 SHA256 的历史制品恢复 lockfile，不能将其视为已入库的永久锁定；到期前必须回填原文。真实浏览器测试仅在 GitHub 托管隔离开发环境执行，未完成生产安全门禁。

### A1 第四批：开发 API 安全边界与锁文件传递

[第四批记录](docs/A1-BATCH4.md)。前批 CI 47456502581 两项成功，浏览器验收已由 job 日志核实。当前仅允许固定回环开发 Host、同源 Origin 及无参数无请求体 GET 健康检查；不信任转发头。加入负向 HTTP 联调及模糊测试。锁文件通过只读日志分段导出公开依赖数据，下一轮验证完整内容后以 Git blob 入库；不是已永久入库。禁止生产部署，A0/A1 未验收，不进入 A2。

第四批修复记录：前端 CI 47457830822 通过，Go 格式检查失败，修复后重测。已将此前固定哈希的锁文件原文纳入版本控制，移除临时制品恢复和日志导出；后续仅使用 npm ci。生产安全门禁仍未完成。

### A1 第五批：Linux 隔离验证与安全验收矩阵

[第五批记录](docs/A1-BATCH5.md)、[安全验收矩阵](docs/SECURITY-GATES.md)。前批 Run 47458725865 Go/Web 均成功，真实 fuzz 日志 631089 次执行通过。新增独立一次性 GitHub Ubuntu VM 中的 systemd 动态用户沙箱验收与构建证据；不是生产安装程序，不运行自托管 runner 或 fork PR 特权测试。实际本批结果待 CI，A0/A1 放行门禁仍未全部完成。

### A1 第六批：供应链扫描门禁

[第六批记录](docs/A1-BATCH6.md)。前批 CI 47460984321 三项任务成功，真实 Linux 隔离日志已核对。新增 Gitleaks、gosec、govulncheck 固定版本扫描，保留报告，发现问题或工具执行失败即阻断；不关闭检查，不等同独立审计。A0/A1 仍有未完成门禁，不进入 A2、不部署。

### A1 第七批：前端安全基线及许可证证据

[第七批记录](docs/A1-BATCH7.md)。前批 CI 47462169128 四项任务成功，扫描日志已核验。新增基于 TypeScript AST 的受限前端 API 策略、负向用例、构建预览 CSP 与真实 HTTP 响应头检查、actionlint 与 CI 权限策略、已安装依赖许可文件库存。仅开发预览，非生产 CSP/认证；完整 A0/A1 安全审核仍未完成，禁止部署。

### A1 第八批：基础工程综合证据与 A0 补充研究

[第八批记录](docs/A1-BATCH8.md)、[研究补充](docs/A0-RESEARCH-SUPPLEMENT.md)。前批 CI 47464154362 四项成功；新增同一 VM 重复构建输出比较、前端实际 bundle 模块和许可库存，补录缺失许可的上游证据。完整 A0 研究、精确版本许可匹配和正式放行仍未完成，不进入 A2。

### A1 第九批：精确许可来源与 A2 架构设计准备

[第九批记录](docs/A1-BATCH9.md) 和 [A2 信任边界设计](docs/ADR-A2-TRUST-BOUNDARY.md)。前批 CI 47465395153 四项成功。新增精确发布元数据、候选许可原文及 NOTICE 清单；补充专业安全项目研究。A2 仅设计，不实现或开放特权操作；A0/A1 未正式放行，禁止生产。

### A1 第十批：固定许可来源与安全公告防御矩阵

[第十批记录](docs/A1-BATCH10.md)、[安全公告矩阵](docs/A0-ADVISORY-MATRIX.md)。前批 CI 47466347837 四项成功，35 个实际映射包候选许可证据齐全。固定两个缺根文本运行时包的发布提交与原文哈希，候选缺口及来源漂移阻断 CI。A0 研究仍未完成，未进入 A2 特权编码或生产部署。

### A1 第十一批：独立构建一致性验证

[第十一批记录](docs/A1-BATCH11.md)。前批 CI 47467347618 四项通过。新独立 hosted VM 对同一提交重新构建 Go 与 Web，比较原 job 输出哈希；核验入库许可文本，补充参考面板任务/恢复入口。结果待 CI，仍非生产或 A2 放行。

### A1 第十二批：故障恢复及阶段放行报告

[第十二批记录](docs/A1-BATCH12.md)、[A0/A1 放行报告](docs/A0-A1-ACCEPTANCE.md)。第十一批 CI 47468352258 五项通过，独立 VM Go/Web 哈希相等。新增真实隔离服务端口冲突及 SIGKILL 自动恢复测试，继续保留安全门禁，等待真实 CI。报告明确独立审查、许可及竞品研究阻断，不代表 A2 或生产放行。

### A1 第十三批：原生工具来源与候选分发边界

[第十三批记录](docs/A1-BATCH13.md)。前批 CI 47469255754 五项通过，真实端口冲突及进程故障恢复成功。本批核验两个 Rolldown 原生构建工具的精确发布元数据/实际 ELF 和候选 Web 分发文件边界，并归档 Go 工具链许可。完整独立审查及最终分发合规仍未批准；不进入特权实施或生产部署。

### A1 第十四批：原生发布制品来源核验与独立审查准备

[第十四批记录](docs/A1-BATCH14.md)、[独立审查清单](docs/A0-A1-INDEPENDENT-REVIEW.md)。前批 CI 47470203221 五项成功。上游原生绑定发布制品已实际下载，与本项目安装的二进制哈希完全一致；固定来源证据及哈希，CI 待验证。独立审核、传递许可和竞品实装尚未完成，不自动放行 A2 或生产。
