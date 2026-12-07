# 独立授权整合第十八批：真实 SQLite 文件打开边界
第十七批 3f6b92039b8847e8b7826fb14a189520b029cf25 / 47768309159 success；Go、Web、安全扫描通过，Linux 与独立构建 skipped。本批增加 Linux 实验打开接口，固定驱动、URI mode=rw，打开前后检查文件身份，真实 SQLite WAL/SHM 权限验证、拒绝不安全 sidecar 及缺失文件不重建测试。待 CI。依赖可信私有目录和已注册驱动，不能保证 VFS 实际打开 inode 与检查一致，未防御同 UID 恶意并发替换，尚未接入正式路径。恢复防回滚需独立可信状态，留下一批。正式特权执行继续 BLOCKED。
