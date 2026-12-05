# A0 安全公告与自研验收要求（2026-12-05）
仅公开公告摘要和防御需求映射，不复现攻击、不测试第三方服务。以下记录不证明参考项目当前版本仍受影响，也不证明 WardPanel 更安全。
| 公告来源 | 防御主题 | WardPanel 预定验收 |
|---|---|---|
| [NVD CVE-2021-3156](https://nvd.nist.gov/vuln/detail/CVE-2021-3156) | 特权程序输入解析和本地提权风险 | SEC-01/03：最小 broker，动作 schema、长度限制、拒绝未知字段、模糊测试、普通 UID 无通用 sudo；A2 真实隔离测试 |
| [1Panel GHSA-mg24-6h5c-9q42](https://github.com/1Panel-dev/1Panel/security/advisories/GHSA-mg24-6h5c-9q42) | 应用商店持久型 XSS | SEC-08/11：应用元数据不可信，纯文本显示或受审计清洗，CSP 作为纵深防护，合成测试验证无法执行脚本；A8 待实现 |
| [NVD CVE-2026-101008](https://nvd.nist.gov/vuln/detail/cve-2026-101008) | BaoTa 文件合并处理边界 | SEC-04：文件合并/上传与资源 ID 绑定，受限目录、严格长度和配额、路径与符号链接负向测试；A4 待实现 |
| [NVD CVE-2026-41940](https://nvd.nist.gov/vuln/detail/CVE-2026-41940) | 管理面板认证边界失效 | SEC-02/08：全路由授权矩阵、会话撤销、身份存储不可用拒绝高危动作、认证与独立授权双层验证；A2/A3 待实现 |
状态：设计要求已记录，未实现的对应安全门禁保持 BLOCKED。尚未全面检索所有六个参考项目公告，未核对全部公告影响版本或修复提交，未实装竞品。
