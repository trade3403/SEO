import React, { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Alert, Card, Typography } from 'antd';
import { ProLayout } from '@ant-design/pro-components';
import 'antd/dist/reset.css';
function App() {
 const [status, setStatus] = useState('检查中');
 useEffect(() => {
  const controller = new AbortController();
  fetch('/api/v1/health', {signal: controller.signal}).then(async r => {
   if (!r.ok) throw new Error('HTTP error');
   const data = await r.json();
   setStatus(data.status === 'ok' ? '正常' : '异常');
  }).catch(() => { if (!controller.signal.aborted) setStatus('连接失败'); });
  return () => controller.abort();
 }, []);
 return <ProLayout title="SEO 运营中心" layout="side" route={{path:'/',routes:[{path:'/',name:'运营总览'}]}}>
  <Typography.Title level={2}>运营总览</Typography.Title>
  <Card title="服务健康"><Alert message={status} type={status === '正常' ? 'success' : status === '检查中' ? 'info' : 'error'}/></Card>
  <Typography.Paragraph>V0.1 A01 工程骨架，业务模块尚未实现。</Typography.Paragraph>
 </ProLayout>;
}
createRoot(document.getElementById('root')!).render(<App/>);
