# A1 第十三批：原生构建工具来源与候选分发边界
前批 47469255754 / d20c6ed3ad86cd346da8145f8ba7c3ef87283647，5/5 success；真实故障恢复已登记。
本批针对两个仍缺少安装目录原文的 Rolldown 1.3.4 dev 平台包核对公共 npm 精确发布身份、版本、integrity、tarball 和声明许可；记录实际 ELF64 x86-64 文件大小/哈希及 publisher gitHead 与固定上游参考 commit 比较。未匹配时保留缺口而非伪造来源。上游 LICENSE 和 THIRD-PARTY-LICENSE 已入库，记录原文哈希。检验当前 dist 只含预期 HTML/JS/CSS，路径、SHA256 与构建库存相符，映射依赖无 dev 或原生绑定，禁止未映射模块；负向测试覆盖额外原生文件、篡改、未知模块、dev 依赖、错误架构。独立构建归档真实 Go 工具链许可和构建信息。不生成正式安装包、不部署、不分发原生工具。
结果待 CI。候选边界并非编译器内联代码或完整发行许可的证明；原生传递依赖人工审查、完整竞品研究/授权实装与独立审核仍有阻断。达到当前基础开发测试后，应处理这些明确阻断，不继续无限添加重复 CI 任务。A2 特权实施保持未放行。

## 第十三批验收
CI 47470203221 / a85bd463bab9c891df889d41ae34797f8ecf5193，5/5 jobs success。Web job 145516664342：3 个 dist 文件、35 个映射包、2 个原生 registry 精确匹配、0 个原生 npm gitHead 与参考 commit 匹配、0 个原生工具进入映射 bundle；artifact 15911570689。实际下载 ZIP SHA256 20ac84bb7203d1708e4b62aba3e5c16385d62b85388dce5ccb6e235451a9728c，两个 npm gitHead 均为 null（不是观察到冲突 commit）。Independent job 145517029453：Go SHA256 3e9a662b9e24705332082bd081c6c33a62cfbbf1d861b458b25fa483ddae5a6b、Web SHA256 e1eb40542dd0224f21ed7e768a3eaae22ab530c79674e456c1b47c6526ffe4df 分别与独立构建相等；artifact 15911118061，下载 ZIP SHA256 869edbbdb5865bb08130b92ddc7cf8c3b4571370f3258e95bf0134e4ee1ed3a1，含 Go LICENSE/PATENTS。Security job 145516664535：23 commits，无泄漏，无已知可达漏洞。非发行批准。
