# 独立授权整合第十七批：Linux 文件身份检查候选
第十六批 bd601eceb5e1a4f74050d8ac036ae4efbf24e64c / 47765899656 success；Go、Web、安全扫描通过，Linux 与独立构建 skipped。本批增加 Linux 文件身份检查及真实文件系统测试：0700 私有目录、0600 普通文件、指定 UID、单硬链接、拒绝符号链接和不安全 sidecar、检测已观察 inode 替换。待 CI。仅检查候选，未接入 SQLite 打开路径；Lstat 存在 TOCTOU，祖先目录及 SQLite VFS 尚未绑定，不能称为竞态安全防替换。后续需真实 SQLite sidecar、可信目录及文件打开边界、恢复防回滚。正式特权执行继续 BLOCKED。
