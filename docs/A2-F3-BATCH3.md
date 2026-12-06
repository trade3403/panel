# A2-F3 第三批：回滚、重开及竞争

第二批 079ecc7a0664099e8ea136cb79d643faf12aa491 / 47665178493，Go 146131409922、Web 146131409856、Security 146131409408 success；Linux 与 independent-build skipped。实际 Go 日志确认 TestCheckpointContract、SQLITE_CHECKPOINT_CONTRACT_PASS、SQLITE_GO_INTEGRATION_PASS。

第三批增加真实隔离 SQLite 回滚事务后重开、提交终态后重开，分别验证 ROLLED_BACK 释放测试锁、NEEDS_INTERVENTION 保留测试锁、审计与版本一致、终态拒绝重启；8 个独立连接竞争同一版本 CAS，要求唯一赢家及单次审计追加。待 CI。这里只是正常 SQL rollback/close/reopen 和 goroutine 多连接测试，不是崩溃、跨进程或提交响应丢失验证；后续再补这些故障测试。未改 schema-v1、运行时、依赖或权限门禁，正式特权实施仍 BLOCKED。
