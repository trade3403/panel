# A0/A1 收尾 R2：许可证与分发边界研发侧复核
日期 2026-12-05。固定输入提交 10156a6d95713486a00432cd591a54f5a0c9eaca；不是独立法律审查或阶段放行。
## R1 验收
Push 47529128953 五项成功；PR 47529135418 三项成功、两项按策略跳过。Security job 145702170898 实际日志：原 unittest 3 项 OK，策略检查成功（R1 新增的 event_regressions 在策略脚本 main 中执行，不额外计作 unittest 数）、SECRET_SCAN_PASS、GOVULNCHECK_PASS。Independent job 145702488716 实际日志 INDEPENDENT_BUILD_PASS。未发现本次 CI 失败。
## R2 实际复核输入
- 固定输入的 LICENSE、go.mod、web/package-lock.json、web/scripts/{notice-evidence,distribution-evidence}.mjs、docs/third-party-register.md、两份 Rolldown 上游许可证原文。
- Web job 145702170793 实际日志：35 个映射包，0 unresolved、0 unresolvedModuleIds、2 registryMatched、2 upstreamCandidates；3 个候选 dist 文件、2 个 nativeRegistryMatches、2 个 nativeVerifiedArtifactMatches、0 nativePublisherCommitMatches。候选 NOTICE 不是发行批准。
- [Web 许可证据](https://github.com/trade3403/panel/actions/runs/47529128953/artifacts/15936706303) API 元数据 digest sha256:377bd011b5ad5f44ef20eb5831b0d1ffb9885c57ae3bfd869dd1429504064816；独立构建 artifact 15936721523 digest sha256:ab73518b93ec365afe726c342ac891350bbec56046850da2b49665d0ba6fbb75。此次核对日志与 artifact 元数据，未重新下载解压 ZIP，不声称已逐项复核实际文本制品。
- 实际解析 lock 118 个非根条目：73 非 dev、45 dev；非 dev 均声明 MIT。dev：MIT 29、MPL-2.0 12、Apache-2.0 2、ISC 1、BSD-3-Clause 1。lock 不是实际安装清单或实际分发清单。
## 边界与义务
| 对象 | 本轮结论 | 发行前需要的证据/处理 |
|---|---|---|
| WardPanel 自研源码 | 根 MIT；go.mod 当前无额外 module | 保留原版权及 MIT 文本，不将第三方统一重许可 |
| Web HTML/JS/CSS | 现有 3 文件，35 个映射包；NOTICE 候选文本存在 | 实际包逐项版权/许可审查；附最终 NOTICE，记录编译器生成/内联代码、样式和图标来源，不能仅以模块映射作全量证明 |
| Go 可执行文件 | go.mod 无外部 module 不代表静态二进制无第三方版权 | 分发时保留 Go BSD-3-Clause 文本；保留 PATENTS，核对实际链接标准库及内嵌来源的额外许可 |
| Rolldown native GNU/musl | 开发构建工具，当前未映射进入 JS bundle；二进制匹配上游发布制品 | 不随候选面板包分发；如未来提供离线工具链、预装镜像或 native 绑定，先核对该目标完整传递许可及源代码义务 |
| Lightning CSS 与其平台包 | 12 个 dev 条目声明 MPL-2.0；不能改标 MIT | 不随候选包分发；若分发 MPL covered software，核实对应源码提供和通知义务；生成 CSS 是否包含上游受保护代码需独立核对 |
| CI 工具、Node/npm、浏览器 | 构建测试环境，不是当前面板发行物 | 若以后随安装包或容器分发，重新盘点，不能直接继承本结论 |
## 原生传递许可证缺口进一步定位
实际读取 Rolldown 固定 commit 7b6091df36258c6c908243ec15549872275e4413 的 Cargo.lock（blob 3a0d3a2d48211fdca78ad90ef60023473560eaf0，401 个 package 段），不是目标平台实际链接清单；不能把 401 个条目全部认定为运行依赖或已审查。
仓库已保存的 THIRD-PARTY-LICENSE 实际含 14 个分隔段，覆盖 Rollup/Evan Wallace、emnapi、WASI runtime、0BSD tslib、BSD ieee754/qs、Apache-2.0 文件系统组件及其他嵌入代码通知。此清单明显包含 WASI/JS 相关内容，不能单独证明 GNU/musl 原生 ELF 的 Rust 传递许可完整性。若将来分发 native，需按固定 target、feature、依赖图、链接内容取得逐项许可证与 NOTICE，不能只依赖工作区 Cargo.lock 或上游根文本。
另实际读取 golang/go go1.27.4 的 LICENSE（blob 2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4）及 PATENTS（blob 733099041f84fa1e58611ab2e11af51c1f26d1d2）：BSD 三条款要求保留版权、条件、免责且不得擅用名称背书；专利授予有范围及诉讼终止条件。此为上游文本核对，不是对本次 CI ZIP 内每个文件的比对。
## 决策及待办
仅登记研发侧范围结论，不新增运行依赖、不修改发行物、不创建生产发行包、不降低原门禁。原生工具传递许可、全部最终分发内容及独立人工复核仍 BLOCKED。下一步 R3：补齐公开竞品研究范围与公告影响版本/修复信息；授权独立 VM 实装仍需环境和审批。R4 需独立审查人提供可核验意见。保持 main 不变，不启动 A2 特权实现。
