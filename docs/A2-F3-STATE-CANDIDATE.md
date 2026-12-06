# A2-F3 第一批：非特权事务状态机候选

F2 基线 e5e4a665f388dd7d2116c6ae3d5fefbc8945f3ae / 47500420330：Go、Web、Security success，Linux 与 independent-build skipped。真实 Go 日志已核对：提交前后响应错误恢复、跨进程同请求 1 New/3 Existing、异请求 1 New/3 Denied，48 checksum 匹配。驱动生产引入未批准。

本批新增纯 Go checkpoint 模型与 144 种转换组合、12 项锁释放边界测试。未知状态、自循环、跳步、终态自动转换均拒绝。NEEDS_INTERVENTION 保留锁。模型不是实际执行许可，也不证明外部副作用已完成。未修改 schema-v1、API、依赖及特权边界。

待 CI。下一批研究持久化版本、CAS、原子审计与锁释放、未知提交恢复；独立审核及正式特权实施继续 BLOCKED。
