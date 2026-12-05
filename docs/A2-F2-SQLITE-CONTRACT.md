# A2-F2 SQLite 事务合约候选（第一批）
A2-F1 ab4796c0a47e82f13b0e6381d932cec1bec98e17 / 47490370480：Go 145581490250、Web 145581489986、Security 145581490240 success；Linux 145581490892 与 independent-build 145581666367 skipped。26 个协议负向子测试通过；原始凭证 fuzz 552653、原始请求 fuzz 871860（各15s，合计1424513次），原健康接口651701次单独计算。
新增真实 SQLite STRICT 表、资源当前主体/代次/策略检查、唯一资源锁、nonce 唯一 issuer/key_id/nonce、操作与审计意图外键。CI 使用已存在的 Python 标准库 sqlite3 作为测试驱动，仅测试合约，不是运行时语言或正式 Go 驱动选型。无 go.mod/依赖改变、无服务、无真实资源操作。BEGIN IMMEDIATE、WAL、FULL sync、foreign_keys、busy_timeout；测试合成已可信输入、锁/预约/审计/nonce 原子提交、重开、防重放、事务失败回滚、FK 与 schema 检查、两组各8个独立连接的并发竞争。
本批只有 AUTHORIZED 初态；锁不释放、状态机/审计投递/可信身份与验签接入、数据库错误分类、提交结果不确定的恢复、多进程/真实断电、迁移与权限、正式 Go 驱动许可及供应链均未验收。nonce 消费由同一测试事务完成，不声称 schema 能防任意数据库写者绕过；持久预约不是完成。Python 仅 CI，全部自研运行时仍 Go。独立审核和正式特权实施保持 BLOCKED；本批 CI 待结果。
