# 第十八批修复一：真实 SQLite 附属文件创建策略
失败证据：854c9bd1adbb4253f3bb71a079a0e924347da5e1 / 47770757679 / job 146466402630，TestInspectedRealSQLiteFile 在创建 WAL/SHM 后 identity.Recheck 返回 reservation unavailable（601 行）。原日志未记录具体文件模式；推测驱动附属文件创建受到默认 umask 影响，尚未证实。修复：非并行 fixture 测试在创建前设置进程 umask 0077，结束恢复；新增附属文件实际权限和失败诊断，不放宽 0600/0700 检查、不事后 chmod 掩盖创建权限。本修复不等于生产服务已配置 umask，仍需独立部署验证。待 CI。
