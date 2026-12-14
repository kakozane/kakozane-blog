import { DownloadOutlined, FilePdfOutlined, PictureOutlined } from '@ant-design/icons'
import { Alert, Button, Card, Empty, Form, Input, Segmented, Select, Space, Typography, Upload, message } from 'antd'
import dayjs from 'dayjs'
import { useEffect, useRef, useState } from 'react'

import { getSite } from '../api/site'
import { listUsers } from '../api/users'
import { downloadCardPdf, downloadCardPng, drawVisitorCard, type VisitorCardTheme } from '../lib/visitor-card'
import type { User } from '../types/user'

type CardForm = { userId?: number; message: string; signature: string; theme: VisitorCardTheme }

const DEFAULT_MESSAGE = '愿这个冬天有热茶、好书和刚刚好的雪。感谢你来到这里，留下一段温暖的足迹。'
const MAX_BACKGROUND_SIZE = 10 * 1024 * 1024

export default function VisitorCard() {
  const [form] = Form.useForm<CardForm>()
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [users, setUsers] = useState<User[]>([])
  const [keyword, setKeyword] = useState('')
  const [loadingUsers, setLoadingUsers] = useState(false)
  const [background, setBackground] = useState<{ image: ImageBitmap; name: string } | null>(null)
  const [generated, setGenerated] = useState<User | null>(null)
  const [stale, setStale] = useState(false)
  const [exporting, setExporting] = useState<'png' | 'pdf' | null>(null)

  useEffect(() => {
    void getSite().then(site => { if (!form.getFieldValue('signature')) form.setFieldValue('signature', site.title) }).catch(() => undefined)
  }, [form])

  // 输入停顿 300ms 后再按账号或昵称搜索读者。
  useEffect(() => {
    let cancelled = false
    const timer = window.setTimeout(() => {
      setLoadingUsers(true)
      listUsers(1, keyword)
        .then(data => { if (!cancelled) setUsers(data.items) })
        .catch((cause: unknown) => { if (!cancelled) message.error(cause instanceof Error ? cause.message : '用户加载失败') })
        .finally(() => { if (!cancelled) setLoadingUsers(false) })
    }, 300)
    return () => { cancelled = true; window.clearTimeout(timer) }
  }, [keyword])

  useEffect(() => () => background?.image.close(), [background])

  async function chooseBackground(file: File) {
    if (!file.type.startsWith('image/')) { message.error('请选择图片文件'); return }
    if (file.size > MAX_BACKGROUND_SIZE) { message.error('背景图片不能超过 10MB'); return }
    try {
      const image = await createImageBitmap(file)
      setBackground({ image, name: file.name })
      setStale(true)
    } catch { message.error('图片无法读取，请换一张试试') }
  }

  function generate(values: CardForm) {
    const user = users.find(item => item.id === values.userId) ?? (generated?.id === values.userId ? generated : null)
    const canvas = canvasRef.current
    if (!user || !canvas) return
    try {
      drawVisitorCard(canvas, {
        name: user.displayName || user.username,
        visitorNo: user.id,
        message: values.message,
        signature: values.signature,
        date: dayjs().format('YYYY.MM.DD'),
        theme: values.theme,
        background: background?.image ?? null,
      })
      setGenerated(user)
      setStale(false)
      message.success('卡片已生成')
    } catch (cause) { message.error(cause instanceof Error ? cause.message : '生成失败') }
  }

  async function download(kind: 'png' | 'pdf') {
    const canvas = canvasRef.current
    if (!canvas || !generated) return
    const filename = `visitor-card-${generated.username}.${kind}`
    setExporting(kind)
    try {
      if (kind === 'png') await downloadCardPng(canvas, filename)
      else await downloadCardPdf(canvas, filename, `欢迎，${generated.displayName || generated.username}`)
    } catch (cause) { message.error(cause instanceof Error ? cause.message : '导出失败') }
    finally { setExporting(null) }
  }

  const canDownload = generated !== null && !stale

  return (
    <section className="admin-page">
      <div className="admin-page-heading"><div><Typography.Title level={2}>访客卡片</Typography.Title><Typography.Text type="secondary">选择读者，生成冬日风格的欢迎卡片并下载图片或 PDF</Typography.Text></div></div>
      <div className="visitor-card-layout">
        <Card title="卡片内容">
          <Form<CardForm> form={form} layout="vertical" initialValues={{ message: DEFAULT_MESSAGE, signature: '', theme: 'night' }} onFinish={generate} onValuesChange={() => setStale(true)}>
            <Form.Item label="访客" name="userId" rules={[{ required: true, message: '请选择要欢迎的读者' }]} extra="标题固定为“欢迎，昵称”，昵称读取自用户资料">
              <Select
                allowClear showSearch placeholder="搜索账号或昵称" loading={loadingUsers}
                filterOption={false} onSearch={value => setKeyword(value.trim())}
                options={users.map(user => ({ value: user.id, label: `${user.displayName || user.username}（${user.username}）` }))}
              />
            </Form.Item>
            <Form.Item label="卡片正文" name="message" rules={[{ max: 90, message: '正文最多 90 字' }]}>
              <Input.TextArea autoSize={{ minRows: 3, maxRows: 5 }} maxLength={90} showCount placeholder="写一段想对访客说的话" />
            </Form.Item>
            <Form.Item label="落款" name="signature" rules={[{ max: 30, message: '落款最多 30 字' }]}>
              <Input maxLength={30} placeholder="默认使用站点名称" />
            </Form.Item>
            <Form.Item label="风格" name="theme" extra={background ? '已使用自定义背景，文字统一为浅色' : undefined}>
              <Segmented disabled={background !== null} options={[{ label: '雪夜', value: 'night' }, { label: '霜晨', value: 'dawn' }]} />
            </Form.Item>
            <Form.Item label="背景图片" extra="可选，不上传则使用内置冬日插画；图片只在本地绘制，不会上传服务器">
              <Space wrap>
                <Upload accept="image/png,image/jpeg,image/webp" showUploadList={false} beforeUpload={file => { void chooseBackground(file); return Upload.LIST_IGNORE }}>
                  <Button icon={<PictureOutlined />}>{background ? '更换图片' : '选择图片'}</Button>
                </Upload>
                {background && <><Typography.Text ellipsis style={{ maxWidth: 160 }}>{background.name}</Typography.Text><Button type="link" onClick={() => { setBackground(null); setStale(true) }}>移除</Button></>}
              </Space>
            </Form.Item>
            <Button block htmlType="submit" type="primary">生成卡片</Button>
          </Form>
        </Card>
        <Card title="预览" extra={<Space>
          <Button disabled={!canDownload} icon={<DownloadOutlined />} loading={exporting === 'png'} onClick={() => void download('png')}>下载图片</Button>
          <Button disabled={!canDownload} icon={<FilePdfOutlined />} loading={exporting === 'pdf'} onClick={() => void download('pdf')}>下载 PDF</Button>
        </Space>}>
          {generated && stale && <Alert className="visitor-card-alert" showIcon type="info" message="内容已修改，重新生成后才能下载" />}
          <canvas aria-label="访客卡片预览" className="visitor-card-canvas" hidden={!generated} ref={canvasRef} />
          {!generated && <div className="visitor-card-empty"><Empty description="选择访客后点击“生成卡片”" /></div>}
        </Card>
      </div>
    </section>
  )
}
