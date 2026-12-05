# A1 第八批：综合构建与许可证据
前批 CI 47464154362 / b30516ef86f9b257f27a9c22c574066ede64247d，4/4 通过；详情见 A1-BATCH7 与 SECURITY-GATES。
本批将真实前端构建的 chunk.module 标识与 renderedLength、package-lock 路径映射、dist 文件 SHA256、许可缺失项汇总；重复执行同一工具链的 build，比较输出哈希和包清单，失败阻断。Linux 构建同一 checkout 重复生成 Go 二进制并 cmp。仅证明同一 runner 重复构建，不声称独立环境或完全可复现发行。
许可制品实际下载核对，见 third-party-register；保存 is-mobile README 的完整许可段、Rolldown 固定版本 LICENSE 和 THIRD-PARTY-LICENSE（上游证据，不自动批准 npm 包），icons-svg 精确版本证据仍缺。实际 bundle 归属映射不能覆盖所有编译器合并或内联情况，记录 unresolved，不当作全面合规。未新增运行时依赖。
A0 追加固定 commit 源码/方法与许可证据，仍有研究和安全公告缺口。继续 A0/A1，所有阻断项均如实保留，未进入 A2，未部署。

## 第八批验收
Run 47465395153 / c2264f05e4f8dbce222ec3bbef70bbf7ddecfeef，四项任务成功。Linux job 145500788947：GO_REPEAT_BUILD_IDENTICAL、LINUX_ISOLATION_PASS、artifact 15909600057。Web job 145500788956：WEB_REPEAT_BUILD_IDENTICAL，3 输出、35 映射包、0 未识别模块路径，两个实际 bundle 缺文本项 @ant-design/icons-svg 与 is-mobile，artifact 15908759754；不证明整个输出不存在内联第三方内容。Security job 145500788573：18 commits 扫描、no leaks found、No vulnerabilities found、WORKFLOW_POLICY_PASS，artifact 15908901248。仍非独立跨环境构建复现或发布许可批准。
