# F3 综合验收及预约整合候选第一批
第六批 1a29554281105563ced590923ea21726cf04ac51 / 47673337327：Go 146157360897、Web 146157360618、Security 146157360827 success；Linux 与 independent-build skipped。实际日志确认提交响应错误 before/after、异常退出、跨进程 CAS、重开、SQLite 集成均通过。
本批新建隔离 schema v2 候选，连接授权预约与检查点、真实资源级测试锁、不可变预约绑定、递增版本、审计及终态释放。真实 SQLite fixture 测试竞争预约拒绝、回滚释放、旧 nonce 仍不可复用、新预约及人工干预保留锁。待 CI。没有迁移已有数据库，不改变 schema-v1 或 Go 预约适配器；直接 SQL 合成输入，不是可信授权接入。仍需 Go adapter v2、CAS 与故障恢复回归、数据库权限和独立审查。正式特权实施继续 BLOCKED。
