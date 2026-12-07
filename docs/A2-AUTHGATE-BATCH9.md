# 独立授权整合第九批：持久化可信来源 schema 候选
第八批 22cbcbf06beb92587f1e664820b6d49290391d56 / 47748317269 success；Go、Web、安全扫描通过，Linux 与独立构建 skipped。本批仅在隔离 SQLite fixture 中建立公钥、不可逆吊销、单调审批版本的持久化约束及关闭重开测试。连接必须开启 foreign_keys 与 recursive_triggers；数据库写入方必须可信，禁止直接开放 SQL，尚无生产迁移、可信主体认证、Go 持久化接口、同事务授权预约、跨进程一致性及防数据库文件回滚保证。下一批实现受限持久化接口并验证连接策略。正式特权执行继续 BLOCKED。待 CI。
