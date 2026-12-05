# A0/A1 独立审查交接清单（待独立审查）
基线：a85bd463bab9c891df889d41ae34797f8ecf5193 / Run 47470203221，5/5 success。第十四批新增原生二进制来源证据与防漂移门禁，需审查最新 commit 的实际 CI。
## 审查输入
- README 产品方向、威胁模型与 A0–A11；docs/A0-A1-ACCEPTANCE.md、SECURITY-GATES.md、ADR-A2-TRUST-BOUNDARY.md。
- Go 健康接口及启动代码、systemd fixture、Web 源码及构建预览、CI workflow 与工具安装脚本；不得把 fixture 作为生产安装方案。
- 47470203221：web-license-evidence 15911570689、independent-build-evidence 15911118061、security-scan-evidence 15911231721、browser-acceptance 15911446095；过期时重建对应提交，保留原有记录。
- 原生来源证据 docs/evidence/rolldown-v1.3.4-binary-origin.json；上游发布 Run 45825252110、GNU artifact 15120253102、musl artifact 15119244325，实际核验 ZIP 与内部二进制哈希。两项 registry gitHead 均缺失，制品匹配不是签名 attestations 证明。
## 需要独立审查人给出的具体结论
1. 本期只有非 root health API 与只读 UI；验证 API 不具备任何系统管理能力、CI fixture 仅在授权托管 VM 运行；记录缺陷及复测。
2. 核验 A0 源码研究覆盖范围和未验证事项；明确是否仍要求授权竞品实装，以及可用独立实验环境。不得访问第三方生产面板。
3. 对当前候选分发边界、35 个映射包、编译器内联代码、Go runtime 与原生 dev 工具传递许可进行人工审查，标记待解决义务；不把 npm 声明或根许可证当成全量审批。
4. 审查工具/依赖、固定 SHA、CI 权限、前端策略局限及 A2 威胁模型；列出严重/高危缺陷的修复、提交和复测证据。
5. 记录 reviewer 身份或可核验审查依据、审查 commit、日期、结论、范围、未覆盖项和是否允许 A2 开发；发布批准独立于研发放行。
## 状态
独立审查尚未发生，审查人尚未指定；本清单不冒充审计报告或批准，不降低既定门禁。不自动合并 main，不运行生产部署。待第十四批通过后可建立单一草稿审查 PR，避免同一 commit 已运行 CI 重复提交。
