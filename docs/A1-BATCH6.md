# A1 第六批：供应链和源码安全门禁
前批真实验收：CI 47460984321，3/3 成功；详见 A1-BATCH5 与 SECURITY-GATES。
新增 security-scans job，GitHub 托管 Linux，权限 contents:read，完整 git 历史 checkout、无持久化凭据。Gitleaks v8.30.1 / gosec v2.30.0 归档固定 SHA256（GitHub release API digest）；govulncheck v1.10.0 通过 Go proxy/sumdb 安装、构建信息核对。无 root、无部署、无新增运行时依赖。工具来源和许可证详见第三方登记。
- Gitleaks 扫描可见完整 Git refs 历史及工作树；100% redaction，输出 JSON。报告仍需限制敏感信息传播；发现真实泄漏需撤销/轮换，不仅删除文件。范围不是其他项目或外部系统。
- gosec 对 Go 源码运行默认规则；不设置 nosec、排除规则或 no-fail。JSON 报告。
- govulncheck 扫描 Go 源码可达已知漏洞（含标准库），文本输出及真实退出码。持续更新漏洞库；无法联网、安装失败或扫描失败不算通过。
- 安全扫描有独立 job，报告归档，不影响此前门禁。CI 成功并不证明无未知漏洞、非完整前端 SAST 或独立安全审计；工具许可传递依赖、签名验证及工具自身安全审查待补齐。暂不分发扫描器。
- 第六批实际结果待 CI。后续先处理扫描结果，补齐 A0 研究、威胁模型及依赖完整审核、前端与 CI 安全检查，评估 A1 放行，不直接进入 A2。

## 第六批验收结果
Commit ae86b9651cddf9cb04b7ad80d8bb7f9bd9d7e76e / Run 47462169128，4/4 jobs 成功。security-scans job 145490105210 实际日志：SECURITY_TOOLS_VERIFIED，15 commits scanned，history/working-tree no leaks found，SECRET_SCAN_PASS，GOSEC_PASS，No vulnerabilities found，GOVULNCHECK_PASS；artifact 15908141202。仅限当次工具规则、可见 Git refs 和已知漏洞库，不是全面独立审计。
