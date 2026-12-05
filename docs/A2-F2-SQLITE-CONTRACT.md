# A2-F2 SQLite 事务合约候选（第一批）
A2-F1 ab4796c0a47e82f13b0e6381d932cec1bec98e17 / 47490370480：Go 145581490250、Web 145581489986、Security 145581490240 success；Linux 145581490892 与 independent-build 145581666367 skipped。26 个协议负向子测试通过；原始凭证 fuzz 552653、原始请求 fuzz 871860（各15s，合计1424513次），原健康接口651701次单独计算。
新增真实 SQLite STRICT 表、资源当前主体/代次/策略检查、唯一资源锁、nonce 唯一 issuer/key_id/nonce、操作与审计意图外键。CI 使用已存在的 Python 标准库 sqlite3 作为测试驱动，仅测试合约，不是运行时语言或正式 Go 驱动选型。无 go.mod/依赖改变、无服务、无真实资源操作。BEGIN IMMEDIATE、WAL、FULL sync、foreign_keys、busy_timeout；测试合成已可信输入、锁/预约/审计/nonce 原子提交、重开、防重放、事务失败回滚、FK 与 schema 检查、两组各8个独立连接的并发竞争。
本批只有 AUTHORIZED 初态；锁不释放、状态机/审计投递/可信身份与验签接入、数据库错误分类、提交结果不确定的恢复、多进程/真实断电、迁移与权限、正式 Go 驱动许可及供应链均未验收。nonce 消费由同一测试事务完成，不声称 schema 能防任意数据库写者绕过；持久预约不是完成。Python 仅 CI，全部自研运行时仍 Go。独立审核和正式特权实施保持 BLOCKED；本批 CI 待结果。

## 第一批验收
a3913edb193a06ed1d15105f6898b67fd358ede5 / 47491369881：Go 145584642424、Web 145584642178、Security 145584642467 success；Linux 145584643346、independent-build 145584934800 skipped。SQLite 3.45.1 六项通过，原始凭证 fuzz 690728、请求 fuzz 867370 次。

## 第二批 Go 适配候选（待 CI）
使用标准库 database/sql 固定连接、检查 PRAGMA 和版本、BEGIN IMMEDIATE、同事务验证资源/锁/审计意图/nonce/请求绑定；失败回滚，状态不确定的连接弃用，提交错误不返回成功。检查 uint64 对 SQLite signed INTEGER 上界。无注册驱动、无服务接入、无真实资源执行。Go 测试仅字段边界及无数据库拒绝；真实 SQL 仍由 CI Python 测试合约覆盖，不等于 Go 驱动集成通过。ReserveVerified 必须由独立可信层提供验签及审批后的 claims，不能暴露给 API。existing 只是预约，不是动作成功。

### 驱动初筛（非批准）
modernc.org/sqlite v1.64.0（https://pkg.go.dev/modernc.org/sqlite@v1.64.0）为无 cgo 候选，需审查 libc、生成物、SQLite/扩展与传递依赖；github.com/ncruces/go-sqlite3（https://github.com/ncruces/go-sqlite3）上游提供 database/sql、wasm2go 路线，需固定版本和审查生成物。二者尚未完成 module graph、sumdb、许可证全文、漏洞、CGO_ENABLED=0 构建和真实 Go SQLite 行为验证，不作性能比较、不改变 go.mod。独立审核和特权实施门禁不变。

## 第二批首次 CI 失败及修复（待复测）
4ece4f259e641d55268d7a956aa8990bcb1f6863 / 47492413532：Go 145587912283、Web 145587912418 success；Security 145587912426 在 Go static security analysis 失败，Linux 145587913827 和 independent-build 145588235612 skipped。Go 实际日志 TestReservationInputBounds 14/14、TestMissingDatabaseFailsClosed、SQLite 六项通过。已下载安全制品 15921610471，ZIP SHA256 4c2ace74f1256f8375dfc4898dfc538df385c2346fad7ef42292925e7ebbfec0 与 GitHub digest 一致；gosec 2.30.0 JSON 两项 HIGH/MEDIUM-confidence G115，store.go L137，uint64 -> int64 generation/policy 窄化转换。上层已有边界校验，不能据此断言真实可利用溢出；本批删除两处窄化，采用正值、上界检查与规范十进制表示比较，补八个边界用例（包括 signed min/max、unsigned max）。不使用 nosec，不排除规则、不降低扫描门禁。仍未注册 SQLite Go 驱动；真实驱动集成待审核。修复结果待 CI。
