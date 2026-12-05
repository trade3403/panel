# A0 补充源码与许可证证据
2026-12-05；只读公开参考项目，不复用源码、不运行竞品、不扫描第三方真实服务。此前 14 文件抽样见 README。
| 项目固定 commit | 文件 / blob SHA | 本轮核对范围 / 设计启示 |
|---|---|---|
| aaPanel/BaoTa 44e6d055aecf93aa633a85c7053c61e62cd40801 | class/panelAuth.py / a50e8f33b22b80959d635af5a83efe9c4983f10b | 794 行文件获取，核对方法清单；主要包含 serverid、订单、优惠券和插件价格信息，不能当作完整登录认证链。WardPanel 商业服务与面板授权分开，不强制官方注册。 |
| 同上 | class/panelSafe.py / 2996db77bed8367d0b15c3a8e406a2194f03a1de | 151 行文件获取，方法清单含 scan、md5sum、PHP/SSH 检查；仅功能观察，不判断检测效果。WardPanel 安全中心后续需独立测试与恢复门禁。 |
| 同上 | license.txt / 89a7ead7835e8d3fccc44a90d1dafcd6350e42ca | 完整自定义许可获取；不复制实现或资源，不声称 MIT。 |
| acepanel/panel 6607f8d6f2c56a736eeeacdd93821f3f761c5dba | internal/middleware/must_login.go / 8aeeece1e4c6df876d6a9881af308e96f2f5cf11 | 83 行文件获取，mustLogin 入口定位；需后续关联路由、身份、资源级授权链。 |
| teknik-github/zenspanel eb802cc1d21e505b0b88ca174087cf34a6de75c5 | agent/safe/safe.go / 72fe0b5e27c0294988fc47d054b2a694b91e5c51 | 76 行文件获取，Username、DBIdent、DBPassword、Domain、PHPVersion、ExtName 参数验证入口定位；WardPanel 独立制定严格动作 schema 与负向测试。 |

以上是文件/方法及根许可核对，并非完整逐行调用链、安全公告或实际对比测试。尚未完成其他参考项目调用链扩展、专业安全项目及公告核对、授权竞品实装；A0 保持 BLOCKED。没有任何安全优越性结论。
