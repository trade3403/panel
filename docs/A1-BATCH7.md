# A1 第七批：前端安全、CI 策略与许可证证据
前批 CI 47462169128 四项全部成功。扫描日志与制品编号已登记于 A1-BATCH6 和 SECURITY-GATES。
本批：
- 基于现有 TypeScript 编译器 AST 检查 src 目录的危险 DOM API、动态执行、长期浏览器存储、额外网络 API、动态 import 及未审查 URL 属性，负向合成测试。此为当前狭窄项目策略，不做数据流分析，不能替代全面 JS/TS SAST；存在间接引用、计算字符串和第三方代码等覆盖限制。
- 仅 Vite 构建预览配置 CSP、frame-ancestors、nosniff、referrer policy、权限策略与 no-store；保留 Ant Design 样式所需 style-src unsafe-inline，脚本不允许 inline 或 eval；不把该开发配置当作正式 TLS/认证/生产安全策略。实际 HTTP 响应头和既有 Chromium 流程同时测试。
- actionlint 固定版本与归档 SHA256，配合仓库狭窄 CI 策略，限制固定 SHA action、read-only contents、官方 hosted runner、无 pull_request_target/workflow_run。策略是当前 YAML 结构约束而非通用工作流安全解析器；不宣称覆盖全部注入/供应链风险。
- 读取实际安装 npm 依赖 package.json 与根目录 LICENSE/COPYING/COPYRIGHT/NOTICE 文件，按 SHA256 归档原文，记录可选未安装、缺失文本、版本和声明。生成库存不代表许可证合规批准；后续需核验缺失、真实 bundle 分发义务和 NOTICE。
新增运行时依赖为零；actionlint 仅 CI，证据见第三方登记。结果待 CI。A0 完整竞品调用链、安全公告及实际分发许可审核仍 BLOCKED，未进入 A2 或生产部署。

## 首轮 CI 失败与修复
Run 47463241936 / commit 4ccb090abadb9a66ea7a03b86493a0b95ce3954b：Go、Web、Linux 三项成功，security-scans job 145493651141 失败。日志显示 actionlint 已正常执行，Python workflow-policy.py 第 16 行 runs-on 负向正则误判（可回溯空白使合法标签被拒绝），AssertionError。Go 静态安全及漏洞扫描仍成功，密钥扫描因前置失败跳过。修复使用逐行 fullmatch 检查固定标签，并新增合法标签、非法 runner、危险事件、写权限、浮动 action 和凭据保留回归用例；密钥扫描改为在前置失败时也执行，不降低安全门禁。Web job 145493651687 实际输出 FRONTEND_POLICY_PASS、PREVIEW_SECURITY_HEADERS_PASS，12 条 BROWSER_PASS，实际安装 93 项、可选未安装 25 项、4 项根许可文本缺失，license artifact 15908311884；后续需核对这 4 项，不能宣称许可审查完成。本次修复等待重测。

## 重测通过
CI 47464154362 / commit b30516ef86f9b257f27a9c22c574066ede64247d，4/4 jobs 成功。Web job 145496661317：FRONTEND_POLICY_PASS、PREVIEW_SECURITY_HEADERS_PASS、license artifact 15908543355；实际安装 93、可选未安装 25、根文本缺失 4。Security job 145496661649：3 组策略回归、WORKFLOW_POLICY_PASS、17 commits scanned、no leaks found、GOSEC_PASS、No vulnerabilities found；artifact 15908248851。全部 CI 通过，不替代完整审查。
