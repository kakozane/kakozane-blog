import { Tabs, Typography } from 'antd'

import VisitorCardServerTab from '../components/VisitorCardServerTab'
import LegacyCanvasCard from './VisitorCard'

export default function VisitorCardConsole() {
  return (
    <section className="admin-page visitor-card-console">
      <div className="admin-page-heading">
        <div>
          <Typography.Title level={2}>冬日访客卡片</Typography.Title>
          <Typography.Text type="secondary">
            统一管理服务端 Node 渲染模板与批量生成任务，使后台预览、PNG 图片和 A4 打印 PDF 保持完全一致
          </Typography.Text>
        </div>
      </div>

      <Tabs
        defaultActiveKey="server"
        items={[
          {
            key: 'server',
            label: '服务端模板与发放（Node 生成）',
            children: <VisitorCardServerTab />,
          },
          {
            key: 'canvas',
            label: '本地 Canvas 临时绘制',
            children: (
              <div className="visitor-card-legacy">
                <LegacyCanvasCard />
              </div>
            ),
          },
        ]}
      />
    </section>
  )
}
