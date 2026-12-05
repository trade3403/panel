# A1 第十批：固定许可证据与安全公告映射
前批 CI 47466347837，4/4 成功。35 个 bundle 映射包候选许可均齐，2/2 精确 npm 发布来源匹配。实际下载制品 15909032505 并读取 published-provenance.json；将两项发布 gitHead、许可证 URL、SHA256 固定入 CI 策略，任何变更需重新审查，候选文本缺失、模块未识别或来源漂移即失败。补充五类负向回归，保存精确提交上游许可原文。没有发布或批准许可证合规。
A0 继续抽样 AcePanel 与 ZensPanel 认证调用链；从公开 NVD 与 1Panel 官方公告提炼自研防御验收要求（见 A0-ADVISORY-MATRIX）。不是全面竞品安全审计或漏洞验证。
仍未完成：完整调用链、所有参考项目安全公告核对、授权实装对比、工具传递许可与独立审查、真实生产安全验收。A2 仅设计，不启动特权功能；不得把开发 CI 当成 A0/A1 完整放行。

## 第十批验收
Run 47467347618 / 7fe6a4b3ce276f29893bd56a25531177112b8f9c，4/4 success。Web job 145507317426：35 包、2 个精确匹配及候选、0 unresolved/未映射、WEB_REPEAT_BUILD_IDENTICAL，artifact 15909949059。Security job 145507317466：20 commits 扫描无泄漏、No vulnerabilities found、WORKFLOW_POLICY_PASS，artifact 15909093828。Linux job 145507317727：GO_REPEAT_BUILD_IDENTICAL、LINUX_ISOLATION_PASS，artifact 15909198621。未批准发行。
