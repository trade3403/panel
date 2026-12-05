# A1 第九批：发布来源、候选许可通知与 A2 设计准备
前批 47465395153 / c2264f05e4f8dbce222ec3bbef70bbf7ddecfeef，4/4 success。两种重复构建实际通过，35 个映射包中两个运行时缺根文本；参见 A1-BATCH8。
本批新增只读精确 npm 元数据匹配、固定上游仓库及发布 gitHead 来源、MIT 候选许可原文获取、35 项映射包候选 NOTICE/索引、缺口记录和四组回归测试。元数据匹配失败即 CI 失败；没有 gitHead 或文本则保留 unresolved 并阻止正式发行批准，不将候选证据错误标为合法批准。外部读取仅固定 npm registry 与 raw.githubusercontent.com，拒绝重定向、限制大小/时间，不执行下载内容。候选原文来源本身还需人工审核。
补充 sudo、OPA、TUF 固定版本文档研究及 A2 ADR 设计；无第三方运行时依赖新增、不实现特权服务。A0 完整调用链/公告/授权实装、安全与许可复核未完成；第九批 CI 通过也不能自动进入 A2。仅修改 trade3403/panel 研发分支。

## 第九批验收
CI 47466347837 / 4aeb78a2ccdaf0343cfc8271253175f4e865d889，4/4 成功。Web job 145504009559 实际 NOTICE_CANDIDATE_NOT_RELEASE_APPROVAL：35 包、unresolved=[]、unresolvedModuleIds=[]、registryMatched=2、upstreamCandidates=2；制品 15909032505（92323 bytes，下载后 SHA256 42bdc1c69231758ef19f378186af00fcbcdc91e09e822e5fd37798b905524443）。Security job 145504009790 扫描19 commits，no leaks found、No vulnerabilities found。Linux job 145504009844 GO_REPEAT_BUILD_IDENTICAL、LINUX_ISOLATION_PASS。全部开发 CI 通过，非法律或生产放行。
