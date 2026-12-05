# A1 第五批：真实 Linux 基础隔离
日期：2026-12-05。前批 commit 28c48b3050a04700f027ff74af081e0e65987d5a，CI 47458725865，两项成功。
Go job 145478646347：格式/vet/race 通过；路由 fuzz 实际 631089 次（15s，2 workers）通过；真实回环负向 HTTP 通过。Web job 145478646035：已入库锁文件固定哈希、npm ci、npm audit 高危门禁、真实 HTTP 联调与 12 条 BROWSER_PASS 日志（含离线场景）通过。依赖制品 15905886439，浏览器制品 15906542262。
本批新增 linux-isolation 独立 job，仅 trade3403/panel 固定研发分支 push、GitHub 托管一次性 VM。不会在 PR 或其他仓库、服务器执行。使用 Ubuntu 系统 sudo 仅创建临时测试目录/服务与读取有限进程属性，不给 panel-api root 或 sudo 权限。动态用户、空 capability 集、NoNewPrivileges、ProtectSystem=strict、ProtectHome、PrivateTmp/Devices、RestrictSUIDSGID、Docker/containerd socket 不可写。启动前验证直接 root 执行拒绝；合成 root-only 文件不可读、0777 合成目录在沙箱中不可写、/proc UID/GID/Cap/NNP、实际监听、服务停止后端口关闭。无真实凭据、无修改生产配置、无安装系统服务，退出清理临时目录；固定时间限制。构建启用 CGO_ENABLED=0，记录 ELF、SHA256、Go 构建信息，不将此称为二进制可重复构建或签名发行。真实本批结果待 CI。
测试使用 shell/系统工具作为 CI fixture，不改变全 Go 自研后端架构。运行环境不符合约束即失败，不能以 mock 代替。现有标准开发 runner 的普通用户可能具有 sudo；本批隔离服务与 runner 用户分离。此验证仍不等于完整 SEC-01（未来独立 authz/exec 密钥/socket/失陷隔离待 A2）、生产系统 hardening 或站点隔离。A0 研究、完整许可审核及供应链扫描仍有缺口。见 SECURITY-GATES.md。不得部署、不得进入 A2。

## 首轮失败与修复
Run 47459980831，Go/Web 成功，linux-isolation job 145482853533 失败。构建证据通过，下载 artifact 15905733952 并实际校验 ZIP SHA256 c711881110bf3bff1345c8b05473de9a27f26f9c259f980fc97223c1cda70db2；root-refusal.txt 为 `timeout: failed to run command ‘/run/wardpanel-ci.w61Ll51T/panel-api’: Permission denied`，isolation.log 为空。实际程序尚未启动，不能据此宣称 root 拒绝测试通过；/run 的执行限制为可能原因，原失败证据未记录挂载参数。将 root 所有的独立临时目录改到 /opt，显式检查 mount noexec，保留 root 执行必须由程序以退出码 1 和固定错误拒绝、动态用户和全部隔离测试。增加 ERR 行号、root 拒绝输出、失败 systemd 状态/日志，使用外层 pipefail + tee 可靠归档；不更改挂载或安全策略、不降低门禁。待重测。

## 重测通过
CI 47460984321，commit dddc20e262f43e6877734bd980149d2d651b38a2，3/3 job 成功。Linux job 145486184212：ROOT_REFUSAL_EXIT_CODE 1、ROOT_EXECUTION_REFUSED、实际 Uid/Gid 63903（四列一致）、五组 Cap 全零、NoNewPrivs=1、DynamicUser=yes、ProtectSystem=strict、ISOLATION_FIXTURE_PASS、LINUX_ISOLATION_PASS；制品 15905619266。仅证明当前开发 API 在一次性托管 VM 的受限服务测试，不宣称整个生产面板安全。
