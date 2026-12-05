# 第三方许可证登记（2026-12-05）
范围：本次通过 GitHub 获取指定 commit 下完整 LICENSE 内容，记录 blob SHA。未导入这些项目的任何源码、素材、脚本或规则库。根许可证不代表全部依赖及文件的许可。最终引入审批须补齐逐文件与传递依赖审查。

| 项目 | 固定 commit | LICENSE blob SHA | 许可 / 使用方式 |
|---|---|---|---|
| acepanel/panel | 6607f8d6f2c56a736eeeacdd93821f3f761c5dba | f84ca8d4cc64af2780ee848eb85b2bea72dd21bf | BSD-3-Clause 风格，含中文免责声明；仅研究，复用前审查全部条款 |
| teknik-github/zenspanel | eb802cc1d21e505b0b88ca174087cf34a6de75c5 | 48028d3f521a62024f65a907d560d7d4067d5f46 | MIT；仅研究 |
| jhd3197/ServerKit | 8a6da421e415305b1302215ca80f30355ac1a6aa | af4b89550cd27c8604106e060dc27d59b219b4ab | MIT；仅研究 |
| 1Panel-dev/1Panel | 283ce138757092ef1a7688589010d1a45e8dba84 | f288702d2fa16d3cdf0035b15a9fcbc552cd88e7 | GPL-3.0；独立实现功能，不复制实现 |
| midoks/mdserver-web | 5b641b908c45425924e49acb9b62ff95381e92fc | f37a89ca4c2dfd40493f5e5e0f809ccc1552b63c | Apache-2.0；仅研究 |
| coollabsio/coolify | 7fa9d342e62733461726c49abb12b5635c7f477a | e3cc59461d6f83676efd1eb85ae82384a10de2a5 | Apache-2.0；仅研究 |
| aaPanel/BaoTa | 44e6d055aecf93aa633a85c7053c61e62cd40801 | 89a7ead7835e8d3fccc44a90d1dafcd6350e42ca | 自定义许可；已有前期抽样，完整复核仍待完成；只研究公开功能，不移植代码 |

首批运行时代码只使用 Go 标准库，没有第三方 Go module。工具链拟锁定 Go 1.27.4（官方 https://go.dev/doc/devel/release 2026-11-10 安全修复版）；具体下载与编译待 CI 验证。CI 使用 actions/checkout v4 commit 11d5960a326750d5838078e36cf38b85af677262 和 actions/setup-go v5 commit 40f1582b2485089dde7abd97c1529aa768e1baff（GitHub 标签解析，固定 SHA）。CI 工具的许可证及传递依赖仍待完整登记，不能视为发行组件审查完成。React/Ant Design/Vite 未引入，锁定版本和依赖许可待前端批次审查。

MIT/BSD/Apache 复用需保留适用声明与 NOTICE；不改变第三方组件的原始许可。所有引入项需记录来源、版本、许可证、用途、依赖、审批与安全状态。待完成项阻止生产发布。

## A1 第二批候选依赖

React/react-dom 19.3.1、Ant Design 6.7.2、Vite 8.4.1、TypeScript 5.9.3、@types/react 与 @types/react-dom 19.3.0；直接版本固定，不代表传递依赖已锁定。Node 22.23.5（https://nodejs.org/en/blog/release/v22.23.5），setup-node v4 SHA 49933ea5288caeca8642d1e84afbd3f7d6820020，upload-artifact v4 SHA ea165f8d65b6e75b540449e92b4886f43607fa02。候选 npm 依赖从公共 registry 解析，禁用 lifecycle scripts；生成 lockfile、SPDX SBOM 与 npm audit 报告后再审核许可证、传递依赖和漏洞。当前环境无法连接 npm，不伪造锁文件；CI 产出候选锁文件，不自动写回仓库。完整许可证与安全审查仍为 BLOCKED，不能发行。

## A1 第三批实查（前批 CI 47455169950）

已下载 artifact 15904645880 并本地解析，ZIP SHA256 f554d8656b2412eb4448af428be71af9d553fe15fef6dc5880eb7a77535c3555；package-lock.json SHA256 51f00beb459f17b32519a009bb7790686a2548aa3ef1f67a6e2e0f2e0998e8c2；118 个非根锁定条目均为 npmjs HTTPS URL 且声明 SHA512 integrity。许可证元数据：MIT 102、MPL-2.0 12、Apache-2.0 2、ISC 1、BSD-3-Clause 1。MPL-2.0 均为 lightningcss 开发依赖及其可选平台包；Apache-2.0 为 detect-libc 和 typescript，均为开发依赖。不得将 MPL 组件重许可为 MIT，发布前需核实实际分发物及对应源代码、NOTICE、许可证义务。元数据不是完整法律审查。SPDX 2.3 SBOM 94 个 packages（当前平台），npm audit 元数据总计 0 漏洞（当次报告）；不表示无未知漏洞。CI 每次重新审计。

当前 connector 无法直接将下载的 65986 字节锁文件从本地工作容器上传入库，暂用只读 actions:read 下载固定制品并校验 ZIP 与锁文件哈希；制品到期 2027-03-05，必须提前回填锁文件原文。禁止重新解析浮动版本作为降级路径。第三方许可全文/实际分发物审查仍 BLOCKED。

## A1 第四批锁文件入库修复

Run 47457830822 Web job 145475660483 的 88 个连续分段完整恢复，Git blob SHA1 校验通过（bc99586847263f1842e365719d4786b5c410411f），已纳入 web/package-lock.json。永久构建不再依赖历史制品有效期，CI 每次校验 SHA256 51f00beb459f17b32519a009bb7790686a2548aa3ef1f67a6e2e0f2e0998e8c2。此前临时方案已移除；许可全文及实际分发物审核仍未完成。

## 第六批 CI 扫描工具登记

仅 CI 使用、不随面板分发、不添加运行时 Go module。2026-12-05 GitHub release API 核验 Gitleaks v8.30.1 Linux x64 归档 SHA256 551f6fc83ea457d62a0d98237cbad105af8d557003051f41f3e7ca7b3f2470eb，MIT LICENSE blob 3c270b36c539ca8fbc4cc1017d3cbb7be1e44bbc；gosec v2.30.0 Linux amd64 归档 SHA256 3fcce2c4e802ff4169217874602a7df355e9a37bcb6ffaa34b08f3d5f336cdfb，Apache-2.0 LICENSE.txt blob 1756c7821626446859e1a11c54789a2b38ec79c6；govulncheck golang.org/x/vuln v1.10.0，pkg.go.dev 版本页及 GitHub tag LICENSE 已核验，BSD-3-Clause blob 2a7cf70da6e498df9c11ab6a5eaa2ddd7af34da4，Go 公共代理及 sumdb 校验。固定版本、固定 release archive digest，安装不执行任意远程 shell，不使用第三方扫描 Action。许可证全文已读取，工具传递依赖/签名和前端实际分发物全面审核仍未完成。

第七批 CI 工具 actionlint v1.7.12：GitHub release API Linux amd64 tar.gz SHA256 8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8；MIT LICENSE.txt 全文 blob 69292aedc9113498e83d72e48d38894f9a2a2eb6，仅 CI 使用，不随发行物分发。新增实际安装 npm 包 license/copyright/notice 文件库存和 SHA256 归档；缺失文本记录为待审查，未完成实际 bundle 对应归属及第三方传递依赖的完整人工许可审核。

## 第八批许可缺失追踪

Run 47464154362 artifact 15908543355，ZIP SHA256 d9117b598c7cb431a9a1be45e25fcf70f03269df01989cf55025eb5426ad52b2，实际下载验证后读取库存：93 已安装（73 非 dev），25 可选未安装，4 项缺根文本：@ant-design/icons-svg 4.6.0、is-mobile 5.0.0（运行时）；@rolldown/binding-linux-x64-gnu 与 -musl 1.3.4（dev）。is-mobile v5.0.0 上游 README.md blob 74b3b263d598ae96df0bce9cbc477cdd99fb8acd 内完整 MIT 许可原文；Rolldown v1.3.4 commit 7b6091df36258c6c908243ec15549872275e4413，LICENSE blob afc0cdbabfb99ed4030bf9be2b852977f1ed72a0、THIRD-PARTY-LICENSE blob d18576bc73c30b397445aa150851692044d33414，已保存原文于 docs/licenses。仍需核实 npm 包与上游精确发布对应关系、原生工具传递许可。icons-svg 4.6.0 精确标签读取失败，master LICENSE blob dfe5c2183e82554ef991024afb81baac82c7e10a 仅供参考，不用浮动分支替代版本证据。新增实际 bundle 模块库存及构建哈希；不可据此断言所有第三方代码来源均已完全映射。宝塔固定 commit license.txt blob 89a7ead7835e8d3fccc44a90d1dafcd6350e42ca 完整获取，自定义许可，不移植。

第八批 Run 47465395153 实际 bundle 35 项映射包，0 未识别模块路径、2 缺文本运行时项（icons-svg、is-mobile）；Linux/Web 同 runner 重复构建一致。第九批针对两项运行时包从公共 npm 精确版本端点核对 tarball/integrity/name/version/license 与锁文件和安装库存一致，使用白名单仓库及发布 gitHead 读取候选原文，不接受 master 替代，不自行生成许可原文。生成仅供审核的第三方 NOTICE 与缺口索引；没有自动合规批准，仍需审查真实分发物、dev 原生工具传递义务及版本来源真实性。

第九批真实制品 15909032505 验证：icons-svg 4.6.0 发布 gitHead 7f2516ac91226d2b41f93b35cb5197c8d94f7189，LICENSE SHA256 5d367fb0a07340571542eb4ee8eb1add62d37b71bad6786a57c2e9a86bf76c70，GitHub blob dfe5c2183e82554ef991024afb81baac82c7e10a；is-mobile 5.0.0 gitHead 2708dd8f07d91f354a46b8dff3053abb6b840067，README 许可段 SHA256 66aa9feab8bb39aceebd69f2a357015d57ceab486d3c7a19ff8d3d4110a6d101，README blob 74b3b263d598ae96df0bce9cbc477cdd99fb8acd。两项准确版本及 tarball integrity 匹配，35 映射包候选文本完整。第十批固定发布 commit、来源 URL、原文 SHA256，禁止来源漂移与候选缺口；保存上游原文。此证据不等同全部分发合规/独立法律审核。

第十批 Run 47467347618 Web job 145507317426 真实固定许可来源验收通过，artifact 15909949059，35 包候选、2 精确来源、0 缺口。第十一批同时核验入库许可原文与固定哈希，不依赖之前制品作为永久文件。人工许可审查及原生构建工具分发义务保持未完成。

第十三批：针对 @rolldown/binding-linux-x64-gnu 与 -musl 1.3.4 两个实际安装 dev/optional 包，CI 核验精确 registry 元数据与已提交 lock 的 integrity、tarball、版本、许可匹配；记录 publisher gitHead 是否匹配已取得 Rolldown v1.3.4 固定参考 commit，实际 ELF64 x86-64 二进制哈希和上游两份许可原文哈希。未确认发布 commit 匹配前不声称匹配；记录 devOnly、mapped bundle 未包含，不把该结果视为所有编译器内联代码审查。dist 仅允许明确的 HTML/JS/CSS，哈希与前批构建库存一致；独立构建归档实际 Go 工具链 LICENSE/PATENTS（如有）。原生工具传递许可及全部最终分发物法律复核仍为 BLOCKED。

## 第十四批：原生绑定发布制品实证
第十三批实测两个 npm manifest gitHead 均为 null。通过 GitHub 公开 Rolldown release v1.3.4（2026-11-26，target 7b6091df36258c6c908243ec15549872275e4413）定位同 commit Publish to NPM Run 45825252110（success），Publish npm Packages job 139936710839（success；下载绑定制品、移动制品、发布绑定包及等待发布均成功）。读取固定 commit 的 publish-to-npm.yml blob fc03a5957f79d64399f319b76644b9019f4aa28a、reusable-release-build.yml blob b9594cb26f63208817e9b635c945a21d4e387943、packages/rolldown/package.json blob 663ace1fb04c313670b7e74d1cbbba258add70db。Release 附件是 debuginfo，不拿其 hash 冒充绑定 hash。实际下载上游两个绑定 artifact，ZIP SHA256 与 GitHub API digest 一致，ZIP 中 .node 的大小和 SHA256 与 WardPanel 47470203221 的实际安装文件一致；详细数值及制品 ID 见 docs/evidence/rolldown-v1.3.4-binary-origin.json。原生发布二进制来源匹配已实证，但非签名 attestations 验证或源码独立构建，原生全部传递许可证义务仍需人工复核。开发 CI 固定已核实二进制 digest，不依赖上游制品再次下载；更新版本须重新审查。
