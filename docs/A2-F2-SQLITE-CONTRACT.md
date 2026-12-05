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

## 第二批修复验收
faedfe63184f2a5535cfd153dd39016f4e3f6147 / 47493275096：Go 145590600880、Web 145590600649、Security 145590600849 success；Linux 145590601979、independent-build 145590841518 skipped。TestSQLiteRevisionComparison 8/8、14 输入边界、无数据库拒绝、SQLite 3.45.1 六项通过；凭证 fuzz 379123、请求 fuzz 864142。G115 修复后安全任务通过，无规则屏蔽。
## 第三批：固定候选驱动来源库存（待 CI）
选择 github.com/ncruces/go-sqlite3 v0.38.1 进行隔离来源调查，尚非正式运行时选型。通过 pkg.go.dev 的 v0.38.1/vfs 条目确认 2026-11-25 版本与 MIT 标识；读取上游该标签 go.mod（Git blob f554ddbc473279ca96261a8cf4211918912a7b2c）、LICENSE（9bdc1df48172422f48100683c16684e071095d3c）、README.md（a192ddf2a6032682c5f81369dba6744b4fde7143）、driver/driver.go（f2fb5dba1d2a63eac8418e19947fef1b12b8308d）。Go 1.26.0 最低要求，MIT 正文已读；上游使用 wasm2go 生成代码、纯 Go VFS，driver 注册 sqlite3。实际 go.mod 明确依赖 sqlite3-wasm/v6 v6.7.35401、julianday v1.0.0、sort v1.0.3、wbt v1.0.0、x/sys v0.50.0 及扩展/测试依赖，不能把 README 简述当完整依赖图。driver 源码含 unsafe，VFS 和生成物需进一步审查。参考 https://github.com/ncruces/go-sqlite3/tree/v0.38.1 和 https://pkg.go.dev/github.com/ncruces/go-sqlite3@v0.38.1/vfs。公开 tag API 查询未获准，不声称固定 tag commit 或签名验证；固定文件 blob 作为本批比对锚点。
比较候选 modernc.org/sqlite v1.64.0 的 Go Packages 上游说明：https://pkg.go.dev/modernc.org/sqlite@v1.64.0，BSD-3-Clause、SQLite public domain、sqlite-vec MIT、要求 libc 版本配合。未对两者进行性能测试，不作安全优劣断言。
新增隔离临时模块下载/库存任务：固定 proxy.golang.org、sum.golang.org、无 direct/VCS 回退或私有 checksum 例外，独立缓存、无 replace、校验模块和已读标签文件 blob，归档 go.mod/go.sum、module graph、模块下载 JSON、许可证/NOTICE/PATENTS 等原文和 SHA256、缺失报告。没有运行第三方源码、没有修改仓库根 go.mod/go.sum、没有驱动注册，不代表许可证合规、无漏洞或真实 Go SQLite 集成完成。下一批读取实际库存、检查传递许可与生成物来源，确认候选测试准入后才在隔离测试模块编译并做 Go 数据库事务集成。正式 A2 和独立审核门禁不变。

## 第三批首次 CI 与清理修复（待复测）
a73c5a9cc9363d8a264c73a911e2747cca26f236 / 47494385745：Web 145594095652、Security 145594095934 success；Go 145594095924 在 Collect pinned SQLite driver source and notice inventory 步骤失败；Linux 145594096629、independent-build 145594410428 skipped。真实日志先输出 all modules verified 和 SQLITE_DRIVER_INVENTORY（15 selected、15 downloaded、34530 notice bytes、missing_root_notice=[]），随后 EXIT trap rm 无法删除默认只读模块缓存，Permission denied，导致步骤失败。库存日志不等于完整许可批准；本批只修复清理：对本次 mktemp 专用 GOMODCACHE 使用 go clean -modcache，再移除专用工作区，保留原退出状态，任何清理失败仍阻断；不使用 sudo、全局缓存清理、权限放宽或忽略失败。成功时记录 SQLITE_DRIVER_WORKSPACE_CLEANED。复测结果及制品内容待核对，无运行时依赖变更。

## 第三批复测验收
 d5c0f33e3f1490605cf2f02a592aad517c882438 / 47495240844：Go 145596755617、Web 145596755482、Security 145596755616 success；Linux 145596756436、independent-build 145597020608 skipped。实际 SQLITE_DRIVER_WORKSPACE_CLEANED，15 个模块校验通过，SQLite 合约 6/6；授权协议 fuzz 595645 + 860018。库存制品 15922461525 已实际下载，29556 bytes，SHA256 caaccb15af57a5b18d790364195670727c08412777129921a85556c70be1c323 与 GitHub 一致；逐个校验21份许可/专利文件的字节数和 SHA256，合计34530 bytes。根许可初筛：6 MIT、2 MIT-0、6 BSD-3-Clause、1 CC0-1.0；另有4份 PATENTS、wasm parser MIT、adiantum internal/xchacha 混合许可文本。初筛不是法律意见、完整代码来源审核或正式许可批准。尤其 wasm 生成物、SQLite 原始 C 与构建链、实际链接依赖和 unsafe 待进一步审查。
## 第四批：隔离真实 Go SQLite 集成候选（待 CI）
从上述实际制品固定15模块30条 go.sum 到 scripts/ci/fixtures/sqlite-candidate.sum。只在临时模块复制本项目 authprotocol/authstore 及测试，先从固定 proxy 下载并校验全部和锁文件一致，再禁用代理、整理临时依赖、验证所有剩余校验和属于已审查库存；记录实际测试依赖列表、临时 go.mod/go.sum、日志。CGO_ENABLED=0，不在正式仓库 go.mod 注册驱动。真实 Go 测试覆盖预约及数据库重开、重放/资源冲突、审计注入失败全部回滚、两组8协程竞争、错误 schema 拒绝；非特权临时数据库。该批只批准隔离候选测试，未批准运行时选型。驱动集成未做 race（CGO=0），未验收真实进程崩溃、提交确认丢失、状态转换/锁释放、候选依赖漏洞与实际生成物来源、最终许可归档。独立审查门禁及正式 A2 实施限制保持。

## 第四批首次 CI 失败与修复（待复测）
205c24dc72ca23c45df97b6a96d65af23d04b95f / 47496464577：Web 145600581533、Security 145600581755 success；Go 145600581665 在 Isolated pinned Go SQLite integration 失败，Linux 145600582951、independent-build 145600883742 skipped。实际日志 go mod download 后 checksum 比对及 all modules verified 成功，随后 GOPROXY=off 的 go mod tidy 报 module lookup disabled 两次；未进入 Go SQLite 集成测试，具体被查询的 module 未由日志指出，不能断言已经查明其名称。制品 15922078430 仅失败阶段证据。修复策略：临时模块根据同一已固定的15个模块精确生成显式 require，移除可能解析无关上游测试依赖的 tidy；保持下载 checksum 全量匹配、go mod verify、禁用代理后的 -mod=readonly、选定模块集合与锁文件完全一致、测试结束 go.mod/go.sum 不变。增加 SQLITE_LOCKED_GRAPH_PASS 及 selected-modules.txt 诊断。未扩大依赖范围、未解除 GOPROXY=off、未屏蔽任何失败、未修改主项目 go.mod。实际集成结果仍待 CI。

## 第四批第二次失败：实际模块图扩大（待复测）
4239014ca1acffd9bf8e170de14cb860e8c2c36f / 47497243909：Go 145602997559 在 go.sum cmp 失败；Web 145602997250、Security 145602997527 success，Linux 145602998671、independent-build 145603277155 skipped。已实际下载失败制品 15923122401，ZIP SHA256 2c18d6a6790953694c991b4ce168f1945c3c4a4c4f82d4ec190dacc10f54da21 与日志一致。制品 go.mod 确认15个显式 require；download.json 实际24个模块、48个校验值，对比上一库存制品 15922461525 的原30个值全部一致，新增9模块18值，不是单纯排序。新增 go-spew v1.1.0、wasm2go v0.4.22、pkg/errors v0.8.0、go-difflib v1.0.0、testify v1.2.2、x/mod v0.42.0、x/net v0.62.0、x/term v0.48.0、x/tools v0.52.0。尚未执行 Go SQLite 测试。
本次保留原15个显式 require，单独固定真实失败制品48条校验值到 sqlite-expanded.sum，严格逐模块逐版本逐哈希检查下载 JSON 与 go.sum，任何增加/缺失/变更阻断并打印差异；归档实际 go.sum，禁用代理后确认完整24模块图，复用库存程序收集24模块许可证。新增9模块仅准入源码库存，不等于许可/运行批准：实际测试包依赖仅允许原15个模块及本项目；若新模块参与链接则阻断并记录具体名称，待独立审查。本批仍不修改主项目依赖，不允许任意解析或网络回退。CI 结果待验收。

## 第四批复测真实验收
c29f0eb99583b12a1975a7f69e01023e2fa33936 / 47498426866：Go 145606722077、Web 145606722035、Security 145606721877 success；Linux 145606722693、independent-build 145607042510 skipped。48条校验和前后无缺失/增加/变化，24模块库存54169字节、无缺失根许可。实际测试包来自4模块：github.com/ncruces/go-sqlite3 v0.38.1、github.com/ncruces/go-sqlite3-wasm/v6 v6.7.35401、github.com/ncruces/julianday v1.0.0、golang.org/x/sys v0.50.0。真实 SQLite 3.54.1，TestRealSQLiteReserveAndReopen、TestRealSQLiteRollback、TestRealSQLiteConcurrency 两个子测试、TestRealSQLiteWrongSchemaFailsClosed 全部通过；SQLITE_GO_INTEGRATION_PASS，制品15922999616（49582 bytes）。Python SQLite 3.45.1 六项回归通过。非特权隔离候选，未批准主项目引入或真实执行。
## 第五批：进程突然退出恢复（待 CI）
隔离真实 Go SQLite 测试增加两个独立子进程场景：BEGIN IMMEDIATE 后调用同一 reserve 内核，在同一连接确认四种未提交写入后 os.Exit(73)；正常 ReserveVerified 成功后、父进程收到成功响应前 os.Exit(73)。子进程不运行 defer/DB.Close，父进程先关闭全部连接，验证明确边界标记和退出码，超时不算成功。重新打开数据库验证四表原子状态、integrity_check、foreign_key_check；前者重试应 New，后者 Existing，第二次重试必须 Existing，竞争资源请求必须 Denied，不增加锁或审计。未修改运行时代码或依赖，不是 SIGKILL、真实断电、提交指令执行中途断电或 Go driver 返回 COMMIT 错误测试；不声称完成外部副作用恢复、生产数据库、独立审核或全部 A2-F2。下一批补提交结果不确定和跨进程竞争后进入 A2-F3 状态机候选；正式执行仍受独立安全审核限制。

## 第五批实际验收
230d9f8a9f9df562de207bc943a4bd607e957d38 / 47499354504：Go 145609646728、Web 145609646837、Security 145609646734 success；Linux 145609647795、independent-build 145609916469 skipped。实际子进程 before-commit 和 after-commit 均在指定边界 exit=73，SQLITE_ABRUPT_RECOVERY_PASS 两项通过；SQLITE_GO_INTEGRATION_PASS，制品15923688745（49724 bytes）。48校验和及原4实际测试模块不变。普通测试中的 subprocess helper skip 为预期；父测试实际启动子进程并验证退出。
## 第六批：提交响应故障与跨进程资源竞争（待 CI）
在隔离真实 SQLite 测试中增加 test-only database/sql connector 包装，单次 COMMIT 前注入错误、真实 COMMIT 成功后注入错误；其余 SQL 委托原驱动。两者均必须返回 Unavailable，独立连接核验持久状态分别0/4和4/4四表记录，使用原连接池重试分别 New/Existing，再重试 Existing，验证无悬挂事务或重复资源锁/审计。新增两组各4个独立 Go 子进程，通过各自 ready 文件和公共 start 文件同步竞争同一合成资源，同 request/不同 nonce 应1 New/3 Existing，异 request 应1 New/3 Denied；核验四表记录。所有测试仅临时 DB，无生产代码、依赖或特权改变。提交响应错误为测试层注入，不是设备实际 I/O 错误或断电；实际依赖漏洞、驱动生成物和完整许可审查仍待完成。通过后可推进 A2-F3 非特权状态机候选；正式运行接入、独立安全门禁保持未放行。
