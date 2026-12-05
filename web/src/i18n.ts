const zh = {
  overview: '概览', websites: '网站', databases: '数据库', files: '文件', containers: '容器',
  security: '安全中心', backups: '备份', settings: '设置',
  tagline: '免费 · 开放 · 安全', preview: '开发预览 · 非生产环境',
  title: '服务器管理概览', intro: '安全优先的服务器管理平台',
  connection: '后端连接', checking: '正在检查', online: '连接正常', offline: '连接失败',
  refresh: '重新检查', notImplemented: '尚未实现', planned: '该模块正在规划中，当前不提供管理操作。',
  notice: '当前仅验证基础连接，不采集服务器监控数据，不执行系统操作。',
  scope: '当前功能范围', health: '健康检查', free: 'MIT · 全功能免费',
  unknown: '尚未采集', metrics: '服务器资源', language: '界面语言',
};
export type Page = 'overview' | 'websites' | 'databases' | 'files' | 'containers' | 'security' | 'backups' | 'settings';
export type Language = 'zh-CN' | 'en';
export const en: Record<keyof typeof zh, string> = {
  overview: 'Overview', websites: 'Websites', databases: 'Databases', files: 'Files', containers: 'Containers',
  security: 'Security', backups: 'Backups', settings: 'Settings',
  tagline: 'Free · Open · Secure', preview: 'Development preview · Not for production',
  title: 'Server overview', intro: 'Security-first server management',
  connection: 'Backend connection', checking: 'Checking', online: 'Connected', offline: 'Unavailable',
  refresh: 'Check again', notImplemented: 'Not implemented', planned: 'This module is planned. No management operations are available.',
  notice: 'Only connectivity is checked. No server metrics are collected and no system operations are executed.',
  scope: 'Current scope', health: 'Health check', free: 'MIT · All features free',
  unknown: 'Not collected', metrics: 'Server resources', language: 'Interface language',
};
export const dictionaries = { 'zh-CN': zh, en };
export const pages: Page[] = ['overview','websites','databases','files','containers','security','backups','settings'];
