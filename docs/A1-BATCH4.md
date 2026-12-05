# A1 第四批：开发 HTTP 边界与锁文件导出
日期 2026-12-05。前批 commit 861e5b58f953d091bed9404a0a48037298b198a8，Run 47456502581，Go/Web 均成功。
前批 Web job 145471186292 实际日志：LOCK_POLICY_PASS；中英文概览、真实后端在线/不可用、无虚构监控数据、网站占位页、返回概览、英文选项、英文 HTML lang、移动端导航及无横向溢出均有 BROWSER_PASS；browser-acceptance artifact 15903189953。无生产安全证明。
本批开发服务限定 127.0.0.1:17800, :5173, :4173 Host；拒绝未知 Host、跨站 Fetch Metadata、非同源 Origin、带查询或请求体的健康检查。反向代理的 Host/Origin 处理仅适用于当前开发回环约定，不信任 X-Forwarded-* 或 Forwarded；不是正式公网域名/TLS/认证方案。路径、方法仍默认拒绝。加入 Go 单元、路由 fuzz 与真实 curl 负向测试；结果待本批 CI。
锁文件原文 65986 字节，SHA256 51f00beb459f17b32519a009bb7790686a2548aa3ef1f67a6e2e0f2e0998e8c2，预期 Git blob SHA1 bc99586847263f1842e365719d4786b5c410411f；已重新从本地 ZIP 验证。只在本仓库固定研发分支 push 的 CI 输出已核对的公开 lockfile Base64 分段；无 secret、无需 contents:write、不写分支，不在 PR 触发导出。下一批从真实 job log 收集全部分段，经 blob 内容和 SHA 校验后提交 lockfile 并移除临时导出与制品恢复逻辑；如日志不全，不降低校验。此前制品到期仍为临时风险。
未完成：A0 专项研究、安全公告、合法对比实装；第三方完整许可复核；真实非 root/特权隔离环境和完整安全门禁。当前不批准部署，不进入 A2，不改其他仓库。
