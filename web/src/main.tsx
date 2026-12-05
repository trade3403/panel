import React, { useEffect, useRef, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Alert, Button, Card, Col, ConfigProvider, Layout, Menu, Row, Select, Space, Tag, Typography } from 'antd';
import zhCN from 'antd/locale/zh_CN';
import enUS from 'antd/locale/en_US';
import { dictionaries, pages } from './i18n.ts';
import type { Language, Page } from './i18n.ts';
import { checkHealth } from './health.ts';
import type { Health } from './health.ts';
import './style.css';

const { Header, Content, Sider } = Layout;
const { Title, Text } = Typography;
function App() {
  const [lang, setLang] = useState<Language>('zh-CN');
  const [page, setPage] = useState<Page>('overview');
  const [health, setHealth] = useState<Health | 'checking'>('checking');
  const requestID = useRef(0);
  const t = dictionaries[lang];
  async function refresh() {
    const id = ++requestID.current;
    setHealth('checking');
    const result = await checkHealth();
    if (id === requestID.current) setHealth(result);
  }
  useEffect(() => {
    void refresh();
    return () => { requestID.current++; };
  }, []);
  useEffect(() => { document.documentElement.lang = lang; }, [lang]);
  return <ConfigProvider locale={lang === 'zh-CN' ? zhCN : enUS} theme={{ token: { colorPrimary: '#2563eb', borderRadius: 10, fontFamily: 'system-ui, sans-serif' } }}>
    <Layout className="shell">
      <Sider className="side" width={224} theme="dark" breakpoint="lg" collapsedWidth={0}>
        <div className="brand">WardPanel<small>{t.tagline}</small></div>
        <Menu theme="dark" mode="inline" selectedKeys={[page]} items={pages.map(key => ({ key, label: t[key] }))} onClick={({ key }) => { if (pages.includes(key as Page)) setPage(key as Page); }} />
      </Sider>
      <Layout>
        <Header className="top"><Text strong>WardPanel</Text><Space wrap><Tag color="gold">{t.preview}</Tag><Select<Language> aria-label={t.language} value={lang} onChange={setLang} options={[{value:'zh-CN',label:'简体中文'},{value:'en',label:'English'}]} /></Space></Header>
        <div className="mobile-nav"><Select<Page> aria-label={t.scope} value={page} onChange={setPage} options={pages.map(value => ({value,label:t[value]}))} /></div>
        <Content className="content">
          <Title level={2}>{page === 'overview' ? t.title : t[page]}</Title>
          <Text type="secondary">{t.intro}</Text>
          <Alert className="notice" type="info" showIcon message={t.notice} />
          {page === 'overview' ? <Row gutter={[16,16]}>
            <Col xs={24} lg={12}><Card title={t.connection}><Space direction="vertical"><Tag color={health === 'online' ? 'green' : health === 'offline' ? 'red' : 'default'} role="status">{t[health]}</Tag><Button onClick={() => void refresh()} loading={health === 'checking'}>{t.refresh}</Button></Space></Card></Col>
            <Col xs={24} lg={12}><Card title={t.metrics}><Text type="secondary">{t.unknown}</Text></Card></Col>
            <Col span={24}><Card title={t.scope}><Space wrap><Tag color="blue">{t.health}</Tag><Tag>{t.free}</Tag></Space></Card></Col>
          </Row> : <Card><Title level={4}>{t.notImplemented}</Title><Text>{t.planned}</Text></Card>}
        </Content>
      </Layout>
    </Layout>
  </ConfigProvider>;
}
const root = document.getElementById('root');
if (!root) throw new Error('Missing application root');
createRoot(root).render(<React.StrictMode><App /></React.StrictMode>);
