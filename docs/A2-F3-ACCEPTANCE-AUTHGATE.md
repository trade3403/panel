# A2 F3 实验验收归档及授权整合第一批
F3 六批独立检查点和五批整合实验已通过适用 CI。最新基线 4ebd05b1cbfd06d7a55ebec8401ce18bd60180be / 47683474838：Go 146189654701、Web 146189654524、Security 146189654718 success；Linux 与 independent-build skipped。Go 日志确认 SQLITE_V2_SECURITY_BOUNDARIES_PASS、两种提交响应故障恢复、并发、SQLITE_GO_INTEGRATION_PASS。
本批新增 disconnected authgate 合成组合：独立可信来源接口提供审批、上下文、公钥，先严格解码及 Ed25519 验证，再调用 V2 预约接口；七个测试子场景覆盖有效、吊销、过期、策略变化、审批拒绝、签名损坏、非法输入。待 CI。仅 stub 组合验证，不是独立服务或真实可信来源，不保证审批与数据库提交间撤销原子性；下一批需真实 SQLite 组合、独立可信来源与撤销语义设计。F3 实验通过不等于生产验收。完整审计链、数据库权限、真实故障、独立审核尚未完成，正式特权实施 BLOCKED。
