# ADR：A2 信任边界（设计草案，尚未批准实现）
适用 WardPanel 单机 Ubuntu 24.04 amd64 首期。依赖 A0/A1 放行，本 ADR 不授权生产或特权代码执行。
## 信任与职责
- panel-api：普通动态/专用 UID；HTTP 解析、查询与请求提交，无授权签名私钥、sudo、容器 socket、特权数据库文件、通用 shell。
- panel-authz：独立 UID 与 Unix socket；从可信身份会话/独立审批渠道取得身份，不接受 API 自报用户 ID 作为授权依据；默认拒绝，明确主体、资源、动作、策略版本、请求摘要、时限、nonce；短期签名授权，不提供签名任意字节接口。
- panel-exec：最小特权 broker；独立验证签名、受众、期限、资源绑定、规范化摘要和重放；Unix peer credentials 只能验证调用进程，不替代最终用户权限；严格 schema，注册固定动作和资源处理器，拒绝未知字段/路径/动作，不拼接 shell。
- journal：执行器独占持久事务状态；审计包含决定、动作、资源、结果及关联 ID，避免密钥、凭据、原始敏感载荷。授权签名与更新签名密钥分离。不得向 API 暴露写 journal 文件能力。
## 首个可验收动作
先实现不触碰真实业务的隔离 fixture 动作（如固定测试目录内生成受控标记）。先证明非法主体、跨资源、篡改、过期、重放、并发冲突、错误签名全部拒绝；不得提前开放实际 root 网站/防火墙/用户操作。
## 事务
REQUESTED -> AUTHORIZED -> PRECHECK -> PREPARED -> APPLYING -> VERIFYING -> COMMITTED；失败进入 ROLLING_BACK -> ROLLED_BACK 或 NEEDS_INTERVENTION。每阶段记录 durable checkpoint；服务重启从实际状态恢复；崩溃与重放测试验证无双写，不自动跳过未知状态。锁粒度与 journal 持久化方案需后续 ADR 和真实故障测试。
## 放行
SEC-01/02/03/07 分项测试及独立身份隔离、合成失陷测试。拒绝路径证明与可追踪日志必须同时存在。A0/A1 仍有研究、许可、独立安全检查等阻断；本草案仅用于提前设计，不表示已开发。
