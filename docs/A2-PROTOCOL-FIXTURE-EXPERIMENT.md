# A2.1 协议测试原型（隔离实验分支，非实现放行）
基线 52aaedf84bd02645bbd2524bc901bf7a5d641734，Push 47471326712 5/5，PR 47471980423 3 success/2 skipped。原审查 PR #1 与 main 保持不变。
本实验仅新增 _test.go，任何生产构建均不包含该逻辑。无网络、系统操作、数据库、密钥、特权进程、签名授权服务或真实业务资源，不改变既有安全门禁。对纯数据 fixture.marker.create 研究固定 JSON schema、大小上限、版本、动作、合成 ID、单一规范编码。严格重编码对比拒绝重复键、未知字段、替代编码、非规范空白及尾随数据；不是生产授权协议最终编码决策。合成测试没有写文件或其他副作用。真实独立授权、签名、nonce、信任边界、事务及特权实现仍待放行。
新增正负向单元测试及 fuzz seed；当前通用 CI go test -race 运行种子，未增加专用 fuzz 时长任务，不声称已执行长时间 fuzz。实验分支 push-only Linux 隔离与独立构建按原策略跳过，不改变原门禁。待 CI 真实结果后分析。本分支禁止直接合并或部署；独立审核与许可人工复核尚未完成。

## 首次 CI 失败与修复
15b0d91f1c37b175929f93105180aeeedbc28b9e / 47479324759：Web 与 Security 通过，Go job 145546249408 在 Format and vet 的 gofmt -l 检查失败，后续 Go 测试未执行；Linux 与 independent-build 按分支策略跳过。根据真实 gofmt -d 日志修正 16 行 map 字段的空格对齐，不改协议逻辑、测试覆盖或安全门禁。复测结果待实际 CI。

## A2.1 复测通过
 aa52f3e7408481ec589a812f88f1513b6b30c39e / 47480315109，Go 145549425586、Web 145549425435、Security 145549425726 success；Linux 145549427038 和 independent-build 145549697449 skipped。真实 Go 日志 TestCanonicalFixture 16 个负向子测试全过，FuzzFixtureCanonical 三个 seed 全过；原 HTTP health fuzz 635061 executions / 15s，不是授权协议 fuzz 次数。
## A2.2 待 CI
新增 signature_test.go：仅测试代码，临时 Ed25519 密钥、固定域分隔、受众/主体/动作/资源/代次/策略/请求 ID/SHA256/nonce 绑定；固定测试时间、最多 60s 有效期、无时钟偏差宽容。16 项字段变化（分别对正确重新签名和旧签名验证），以及篡改签名、错误公钥、不同请求三个子测试。测试中可信参数是合成输入，未实现独立身份源、撤销或密钥轮换、凭证原始字节解析、持久防重放、审批或任何执行器；可重复验签不等于可重复执行。所有结果待 CI。原审查 PR 不变，不授权实际系统操作。

## A2.2 验收
c13656ce4e55ccad2571ea8d189ac769b1dbd2cc / 47481387092：Go 145552930366、Web 145552930398、Security 145552930124 success，Linux 145552930968 和 independent-build 145553161696 skipped。Go 日志：TestFixtureGrantBinding 19 个负向子测试、TestCanonicalFixture 16 个负向子测试及 FuzzFixtureCanonical 3 个 seed 均通过。
## A2.3 并发防重放模型（待 CI）
新增 test-only replay_test.go，以单进程 mutex 原子关联 nonce 与请求 reservation；所有调用先执行完整签名/上下文验证。相同已接受请求只返回 existing，不授权重复操作；不同请求复用 nonce、相同请求 ID 的不同资源或主体拒绝；新的合法重试 nonce 同样消费。六组顺序子测试和三组各 64 goroutine 的并发测试，检查单一 new、其余 existing 或 denied 以及账本计数。仅内存模型，无真实动作、无终态结果持久化、无跨进程或重启防重放，不证明系统级恰好一次执行。受信上下文仍为合成输入。无依赖变化，不改 A1 PR 或 main；本批 CI 结果待验收。

## A2.3 验收
9eda7b14754e0382698e0796f1ac943f214bd2f4 / 47482399925：Go 145556154619、Web 145556154630、Security 145556154395 success；Linux 145556156253 与 independent-build 145556431268 skipped。真实 Go 日志 TestFixtureReplayLedger 6/6 与 TestFixtureConcurrentReservation 3/3 success（每组 64 协程，共 192）；未证明跨进程或重启持久化。
## A2.4 持久预约账本实验（待 CI）
新增 snapshot_test.go，仅 _test.go 及临时测试目录，使用 Go 标准库文件快照作为持久化语义实验，不是既定 SQLite 实现，未引入未经审核的新数据库依赖。固定 schema、容量上限、规范编码与 SHA256 校验、nonce 和 request 关联不变量；有效请求先验签，再在单写者 mutex 内生成新快照，临时文件写入、Sync、Close、同目录 Rename、目录 Sync 均成功才返回 new/existing。写失败阻断实例，显式重开才恢复。测试包含重开后重放、重试 nonce 持久、拒绝覆盖旧账本、注入 rename 前失败、丢失/截断/校验不符/尾随/超限/孤立 nonce。校验和仅检测意外损坏，不能防恶意写入；单进程单写者、测试目录，不提供跨进程锁、事务回滚、真实崩溃/断电保证或系统执行；未模拟 rename 后失败的结果不确定窗口，后续单独测试。正式 SQLite、持久事务状态机、独立授权、特权代码仍待审核及验收。本批结果待 CI。

## A2.4 验收
ba2032295555fa6aa296731dca142c76e12034ad / 47483487575：Go 145559613421、Web 145559613725、Security 145559613174 success；Linux 145559614415、independent-build 145559891692 skipped。TestSnapshotRecovery、TestSnapshotWriteFailure、TestSnapshotCorruption（6/6 子测试）、并发防重放回归均通过。
## A2.5 故障恢复与回滚实验（待 CI）
将已有快照写入提取为固定测试目录的原子写 helper，增加 rename 后、目录 sync 前的故障注入：实例不确认结果、不继续写，显式重开观察已可见记录并返回 existing。该注入不模拟断电或证明 rename 已耐久。新增 recovery_test.go，仅 _test.go，独立合成 marker 的 old/new 与 journal，PREPARED/APPLYING/VERIFYING/COMMITTED/ROLLING_BACK/ROLLED_BACK/NEEDS_INTERVENTION；5 个前向中断窗口、7 个回滚与未知状态场景、损坏 journal 保留及不确定账本测试。恢复实际读取 marker 与 journal，明确已执行则只提交状态、未执行则终止、已持久化回滚意图才可恢复旧 marker；异常与未知进入 NEEDS_INTERVENTION 并保持，不自动重放前向动作。重复恢复检查终态持久化和无重复回滚。单一合成 marker 无并发系统写者，账本与 marker journal 尚未合并、无实际进程终止/断电、无 SQLite、无真实外部动作或多资源事务保证；后续须单独验收。无运行时新增功能、不修改 A1 PR 或 main，独立审核未完成。

## A2.5 验收
fdcae869e292b84ebb5e9ba7fa2619fe25eba47f / 47484526628：Go 145562980176、Web 145562980132、Security 145562979907 success；Linux 145562981296、independent-build 145563353092 skipped。Go 日志 TestSnapshotUncertainCommit、TestMarkerInterruptionRecovery（5/5）、TestMarkerRollbackAndUnknown（7/7）、TestMarkerDamagedJournal 全过。
## A2.6 审计模型（待 CI）
新增 audit_test.go：仅测试代码与临时目录；固定结构化身份/请求/资源/动作/决定/原因字段及枚举、序号和域分隔 SHA256 前向链、规范化编码、独立传入期望链头校验、单写者原子文件快照。测试验证非法字段拒绝、重开、合成敏感文本和原始 marker 不落盘、记录修改/乱序/截断/未知字段/缺失拒绝、写失败后模拟动作不执行及实例阻断、16 协程并发追加。链头由测试独立传入，没有实现可信外部锚点、签名、长期存储、抗恶意重写或生产审计；上限64条，仅合成模型。审计意图门控只覆盖模拟计数，未与真实动作/事务/授权账本原子耦合；正式审计和 SQLite、独立审核均未放行。A1 固定审查提交与 main 不变。结果待 CI。

## A2.6 验收
0970b18524ca7b3c24685ba3144047f7ccf37d40 / 47485407242：首次 Web 145565791286 在 Chrome debug port 启动超时，Go 与 Security 已通过；同提交失败任务复测 attempt 2 success，Web 145568564623 实际 12 项 BROWSER_PASS 和 PREVIEW_SECURITY_HEADERS_PASS，浏览器证据 15918637487；Go 145568566460（保留通过证据）、Security 145568565945 success，Linux 与 independent-build skipped。没有修改浏览器代码，超时未复现，根因未确定。审计四个主测试通过，完整性五个子测试全部通过。
## A2.7 综合验收实验（待 CI）
新增 integration_test.go，六个合成端到端测试：正常提交与重开幂等、签名篡改零副作用、账本失败零副作用、审计失败保留预约且禁止重试执行、动作后中断依据真实 marker 恢复、未知状态拒绝重放。复用既有签名/账本/审计/恢复模型，独立测试目录单一请求和资源；验证 marker、journal、账本和审计记录，不提供真实服务。明确发现并保留待正式设计解决的边界：预约持久化后审计失败可出现无 journal 的预约，existing 不等于业务完成；恢复后审计补写尚未与终态原子耦合，也不覆盖审计追加成功但确认丢失的去重。审计链头由测试内存保留，没有独立可信锚点。没有实现跨资源、跨进程或系统级副作用恰好一次执行，不能作为生产安全证明。原 A1 PR 与 main 不变，独立审核及正式 SQLite/权限服务仍未放行。本批实际结果待 CI。完成实验后须整理固定提交验收记录与正式实施缺口，不将测试模型 7/7 等同正式 A2 完成。
