# A1 第十一批：独立构建验证与基础工程收敛
前批 CI 47467347618 四项成功，详见 A1-BATCH10。新增 canonical dist digest（按相对路径及文件 SHA256 排序，拒绝符号链接）与回归测试；Web 和 Linux jobs 输出经校验的 SHA256。独立 hosted Ubuntu VM 重新 checkout 同提交、安装固定 Go/Node、npm ci、重新构建 Go 和 Web，使用 needs outputs 仅传递哈希，比较失败阻断。独立 job 只在本仓库固定分支 push 执行，不用 sudo、自托管 runner 或额外写权限。归档两份产物哈希、commit 与对比结果；同操作系统、工具版本与依赖，不声称跨平台/任意环境复现或签名发行。
新增入库精确许可原文与此前上游固定哈希核验，防止仓库文本和实际许可证据漂移。补充其余四个参考面板源码入口与防御要求。
## 放行现状
A0/A1 开发测试证据持续完善；完整调用链和公告范围、原生工具传递许可、独立审核、授权竞品实装仍有缺口。当前 API 仅健康检查，无实际站点/用户管理。A2 设计已记录，未开始特权实现。后续应针对剩余阻断项开展实质研究/审查，不以重复增加相同测试冒充阶段完成。未修改 main、未部署、未操作其他项目。

## 实际验收
Run 47468352258 / 10343dc4e6241c6265d999adffcb1a5e12fd4ee5，5/5 success。Independent job 145510994501：expected_go=actual_go=9b7cb36fc06c8b0eebc2c06f24b8419703abb6600d8c9f7bbe6133cbb721b04c；expected_web=actual_web=e1eb40542dd0224f21ed7e768a3eaae22ab530c79674e456c1b47c6526ffe4df；INDEPENDENT_BUILD_PASS，artifact 15910715775。Web job 145510617578 入库原文哈希及 35 候选通过，artifact 15910387450。Security job 145510617437：21 commits scanned、no leaks found、No vulnerabilities found。Linux job 145510617237：LINUX_ISOLATION_PASS。仅当前提交与相同工具链的独立托管 VM 复现。
