# A2 独立授权整合第二批
第一批 041d1755e93c8c7cec8eb4d91efe436c293af96b / 47685584698：Go、Web、Security success；Linux 和独立构建 skipped。实际日志确认 TestVerifiedReservationBoundary 七个子场景均通过，SQLite 回归通过。
本批在原有固定依赖的隔离模块内增加真实 Ed25519 签名与 SQLite V2 预约生命周期组合测试，覆盖撤销、过期、请求绑定、重复预约、回滚、nonce 重放、新预约及旧终态查询。待 CI。仍使用模拟可信来源，无真实独立授权服务；撤销与预约的原子性、权限隔离及独立安全审查未完成。正式特权实施 BLOCKED。
