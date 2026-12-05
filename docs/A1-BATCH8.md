# A1 第八批：综合构建与许可证据
前批 CI 47464154362 / b30516ef86f9b257f27a9c22c574066ede64247d，4/4 通过；详情见 A1-BATCH7 与 SECURITY-GATES。
本批将真实前端构建的 chunk.module 标识与 renderedLength、package-lock 路径映射、dist 文件 SHA256、许可缺失项汇总；重复执行同一工具链的 build，比较输出哈希和包清单，失败阻断。Linux 构建同一 checkout 重复生成 Go 二进制并 cmp。仅证明同一 runner 重复构建，不声称独立环境或完全可复现发行。
许可制品实际下载核对，见 third-party-register；保存 is-mobile README 的完整许可段、Rolldown 固定版本 LICENSE 和 THIRD-PARTY-LICENSE（上游证据，不自动批准 npm 包），icons-svg 精确版本证据仍缺。实际 bundle 归属映射不能覆盖所有编译器合并或内联情况，记录 unresolved，不当作全面合规。未新增运行时依赖。
A0 追加固定 commit 源码/方法与许可证据，仍有研究和安全公告缺口。继续 A0/A1，所有阻断项均如实保留，未进入 A2，未部署。
