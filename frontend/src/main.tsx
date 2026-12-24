import React, { useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Alert, Button, Card, Form, Input, Typography } from 'antd';
import { ProLayout } from '@ant-design/pro-components';
import 'antd/dist/reset.css';

type User = {id:number; username:string; role:string};
type Credentials = {username:string; password:string};
function App() {
 const [session,setSession]=useState<{access_token:string;user:User}|null>(null);
 const [busy,setBusy]=useState(false);
 const [error,setError]=useState('');
 async function login(values: Credentials) {
  setBusy(true);setError('');
  try {
   const res=await fetch('/api/v1/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(values)});
   if(!res.ok)throw new Error(res.status===429?'请求过多，请稍后重试':res.status===401?'用户名或密码错误':'认证服务暂不可用');
   setSession(await res.json());
  } catch(e){setError(e instanceof Error?e.message:'登录失败');}
  finally{setBusy(false);}
 }
 async function logout(){
  if(!session)return;setBusy(true);setError('');
  try{
   const res=await fetch('/api/v1/auth/logout',{method:'POST',headers:{Authorization:'Bearer '+session.access_token}});
   if(!res.ok&&res.status!==401)throw new Error('退出失败，请重试');
   setSession(null);
  }catch(e){setError(e instanceof Error?e.message:'退出失败');}finally{setBusy(false);}
 }
 if(!session)return <div style={{display:'grid',placeItems:'center',minHeight:'100vh',background:'#f5f7fa',padding:24}}>
  <Card title="SEO 运营中心 · 登录" style={{width:'100%',maxWidth:420}}>
   {error&&<Alert message={error} type="error" showIcon style={{marginBottom:16}}/>}
   <Form<Credentials> layout="vertical" onFinish={login}>
    <Form.Item name="username" label="用户名" rules={[{required:true}]}><Input autoComplete="username"/></Form.Item>
    <Form.Item name="password" label="密码" rules={[{required:true}]}><Input.Password autoComplete="current-password"/></Form.Item>
    <Button type="primary" htmlType="submit" block loading={busy}>登录</Button>
   </Form>
  </Card>
 </div>;
 return <ProLayout title="SEO 运营中心" layout="side" route={{path:'/',routes:[{path:'/',name:'运营总览'}]}}>
  <Typography.Title level={2}>运营总览</Typography.Title>
  {error&&<Alert message={error} type="error" showIcon/>}
  <Card title="当前账号" extra={<Button onClick={logout} loading={busy}>退出登录</Button>}>
   <Typography.Text>{session.user.username} · {session.user.role==='admin'?'管理员':'项目成员'}</Typography.Text>
  </Card>
  <Typography.Paragraph>V0.1 A02 认证基础；项目管理将在 A03 开发。</Typography.Paragraph>
 </ProLayout>;
}
createRoot(document.getElementById('root')!).render(<App/>);
