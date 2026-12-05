# A1 第十二批：真实进程故障与阶段验收报告
前批 CI 47468352258 五项成功；跨 VM 真实哈希见 A1-BATCH11。新增一次性 GitHub hosted VM 现有隔离服务 Restart=on-failure、第二实例端口冲突必须退出 1 且原实例仍健康、仅对合成临时 systemd 单元主进程 SIGKILL、等待新 PID 与恰好一次重启、重新验证 UID/GID/cap/NNP 和文件限制，正常停止后无监听。保留已有隔离检查与失败证据。无真实业务操作、无持久数据，不能证明后续事务或系统重启恢复。待 CI。
新增 A0-A1-ACCEPTANCE.md，归纳已验收范围与真实阻断项。独立审核不可由本次自研替代，竞品实装需独立授权环境；不擅自使用其他服务器，不擅自降低门禁。A2 仅设计，禁止生产。

## 第十二批验收
Run 47469255754 / d20c6ed3ad86cd346da8145f8ba7c3ef87283647，5/5 success。Linux job 145513577021：PORT_CONFLICT_REJECTED、old_pid=3833、new_pid=3906、restarts=1、CRASH_RECOVERY_PASS、LINUX_ISOLATION_PASS；artifact 15910996723。恢复后重新检查身份/cap/NNP 及合成文件限制，停止后监听消失。仅无状态服务进程恢复，不证明真实业务事务恢复或整机重启。
