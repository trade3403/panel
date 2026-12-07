# 独立授权整合第十批：持久化可信来源读取接口
第九批 7c3934075df48e9dbea9186024bda16efc58c324 / 47750448877 success；Go、Web、安全扫描通过，Linux 与独立构建 skipped。本批增加 Go 只读可信来源候选，在同一连接检查 foreign_keys 与 recursive_triggers，单条 JOIN 查询固定主体、审批和未吊销公钥，异常默认拒绝；真实 SQLite 测试覆盖主体隔离、连接策略、密钥副本和吊销。待 CI。本接口仅快照读取，禁止作为正式执行权限；写入 API、同事务预约及跨进程撤销一致性仍待完成。正式特权执行继续 BLOCKED。
