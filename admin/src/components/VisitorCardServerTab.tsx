import {
  CameraOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  CloseCircleOutlined,
  DownloadOutlined,
  EyeOutlined,
  FilePdfOutlined,
  PictureOutlined,
  ReloadOutlined,
  SaveOutlined,
  SyncOutlined,
} from '@ant-design/icons'
import {
  Alert,
  Button,
  Card,
  Form,
  Input,
  Modal,
  Pagination,
  Popconfirm,
  Radio,
  Space,
  Spin,
  Table,
  Tag,
  Tooltip,
  Typography,
  Upload,
  message,
} from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'

import { listMedia, uploadMedia } from '../api/media'
import {
  generateVisitorCards,
  getVisitorCardTemplate,
  listVisitorCards,
  previewVisitorCardHtml,
  proofVisitorCard,
  saveVisitorCardTemplate,
  visitorCardFileUrl,
} from '../api/visitor-card'
import type { Media as MediaItem } from '../types/media'
import type {
  ServerCardTheme,
  VisitorCardProofResult,
  VisitorCardRecord,
  VisitorCardTemplate,
  VisitorCardTemplateInput,
} from '../types/visitor-card'

const DEFAULT_DRAFT: VisitorCardTemplateInput = {
  titleTemplate: '欢迎来到我的博客，{{name}}',
  message: '愿每一段文字，都能陪你度过温暖安静的冬天。',
  signature: '冬日来客纪念卡',
  theme: 'night',
  watermarkText: 'WINTER BLOG · {{name}}',
  backgroundUrl: '',
}

const CARD_BASE_WIDTH = 1122
const CARD_BASE_HEIGHT = 793

function triggerBlobDownload(dataUrlOrBytes: string | Uint8Array<ArrayBuffer>, filename: string, mime?: string) {
  let href = typeof dataUrlOrBytes === 'string' ? dataUrlOrBytes : ''
  let revoke = false
  if (typeof dataUrlOrBytes !== 'string') {
    const blob = new Blob([dataUrlOrBytes], { type: mime ?? 'application/octet-stream' })
    href = URL.createObjectURL(blob)
    revoke = true
  }
  const link = document.createElement('a')
  link.href = href
  link.download = filename
  link.click()
  if (revoke) setTimeout(() => URL.revokeObjectURL(href), 1000)
}

function base64ToBytes(base64: string): Uint8Array<ArrayBuffer> {
  const binary = atob(base64)
  const buffer = new ArrayBuffer(binary.length)
  const bytes = new Uint8Array(buffer)
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i)
  }
  return bytes
}

function formatTime(value: string | null): string {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString('zh-CN', { hour12: false })
}

export default function VisitorCardServerTab() {
  const [templateMeta, setTemplateMeta] = useState<VisitorCardTemplate | null>(null)
  const [rendererReady, setRendererReady] = useState(true)
  const [draft, setDraft] = useState<VisitorCardTemplateInput>(DEFAULT_DRAFT)
  const [sampleName, setSampleName] = useState('林晚晴')
  const [previewHtml, setPreviewHtml] = useState('')
  const [previewError, setPreviewError] = useState('')
  const [loadingTemplate, setLoadingTemplate] = useState(true)
  const [savingTemplate, setSavingTemplate] = useState(false)
  const [proofing, setProofing] = useState(false)
  const [proofResult, setProofResult] = useState<VisitorCardProofResult | null>(null)

  const [cards, setCards] = useState<VisitorCardRecord[]>([])
  const [cardsTotal, setCardsTotal] = useState(0)
  const [cardsPage, setCardsPage] = useState(1)
  const [searchText, setSearchText] = useState('')
  const [queryFilter, setQueryFilter] = useState('')
  const [loadingCards, setLoadingCards] = useState(false)
  const [issuingAll, setIssuingAll] = useState(false)
  const [issuingUserId, setIssuingUserId] = useState<number | null>(null)
  const [viewCard, setViewCard] = useState<VisitorCardRecord | null>(null)

  const [mediaOpen, setMediaOpen] = useState(false)
  const [mediaItems, setMediaItems] = useState<MediaItem[]>([])
  const [mediaTotal, setMediaTotal] = useState(0)
  const [mediaPage, setMediaPage] = useState(1)
  const [loadingMedia, setLoadingMedia] = useState(false)

  const previewWrapRef = useRef<HTMLDivElement>(null)
  const [previewScale, setPreviewScale] = useState(0.56)

  const loadTemplate = useCallback(async () => {
    setLoadingTemplate(true)
    try {
      const res = await getVisitorCardTemplate()
      setTemplateMeta(res.template)
      setRendererReady(res.rendererReady)
      setDraft({
        titleTemplate: res.template.titleTemplate,
        message: res.template.message,
        signature: res.template.signature,
        theme: res.template.theme === 'dawn' ? 'dawn' : 'night',
        watermarkText: res.template.watermarkText,
        backgroundUrl: res.template.backgroundUrl,
      })
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '读取访客卡片模板失败')
    } finally {
      setLoadingTemplate(false)
    }
  }, [])

  const refreshCards = useCallback(async (page = cardsPage, q = queryFilter) => {
    setLoadingCards(true)
    try {
      const res = await listVisitorCards(page, 12, q)
      setCards(res.items)
      setCardsTotal(res.total)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '读取用户卡片状态失败')
    } finally {
      setLoadingCards(false)
    }
  }, [cardsPage, queryFilter])

  useEffect(() => {
    void loadTemplate()
  }, [loadTemplate])

  useEffect(() => {
    void refreshCards(cardsPage, queryFilter)
  }, [cardsPage, queryFilter, refreshCards])

  const hasPending = useMemo(() => cards.some((item) => item.status === 'pending'), [cards])

  useEffect(() => {
    if (!hasPending) return
    const timer = window.setInterval(() => {
      void listVisitorCards(cardsPage, 12, queryFilter)
        .then((res) => {
          setCards(res.items)
          setCardsTotal(res.total)
        })
        .catch(() => undefined)
    }, 2500)
    return () => window.clearInterval(timer)
  }, [cardsPage, hasPending, queryFilter])

  useEffect(() => {
    const el = previewWrapRef.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const update = () => {
      if (el.clientWidth > 0) setPreviewScale(el.clientWidth / CARD_BASE_WIDTH)
    }
    update()
    const observer = new ResizeObserver(update)
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const titleValidationError = !draft.titleTemplate.includes('{{name}}')
    ? '欢迎标题模板需保留 {{name}} 占位符'
    : ''

  useEffect(() => {
    if (loadingTemplate || titleValidationError) return
    let cancelled = false
    const timer = window.setTimeout(() => {
      void previewVisitorCardHtml({ ...draft, sampleName })
        .then((res) => {
          if (!cancelled) {
            setPreviewHtml(res.html)
            setPreviewError('')
          }
        })
        .catch((cause) => {
          if (!cancelled) {
            setPreviewError(cause instanceof Error ? cause.message : '预览渲染失败')
          }
        })
    }, 280)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [draft, loadingTemplate, sampleName, titleValidationError])

  const openMediaPicker = useCallback(async (page = 1) => {
    setMediaOpen(true)
    setMediaPage(page)
    setLoadingMedia(true)
    try {
      const res = await listMedia(page)
      setMediaItems(res.items)
      setMediaTotal(res.total)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '加载媒体库失败')
    } finally {
      setLoadingMedia(false)
    }
  }, [])

  async function handleSaveTemplate() {
    setSavingTemplate(true)
    try {
      const res = await saveVisitorCardTemplate(draft)
      setTemplateMeta(res.template)
      setRendererReady(res.rendererReady)
      message.success(`已保存并发布为模板 v${res.template.version}`)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '保存模板失败')
    } finally {
      setSavingTemplate(false)
    }
  }

  async function handleProofRender() {
    setProofing(true)
    try {
      const res = await proofVisitorCard({ ...draft, sampleName })
      setProofResult(res)
      message.success(`Node 真实校对完成（耗时 ${res.costMs} ms）`)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : 'Node 校对渲染失败')
    } finally {
      setProofing(false)
    }
  }

  async function handleGenerateUser(userId: number) {
    setIssuingUserId(userId)
    try {
      await generateVisitorCards({ userId })
      message.success('已加入 Node 渲染队列，请稍候')
      await refreshCards(cardsPage, queryFilter)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '入队失败')
    } finally {
      setIssuingUserId(null)
    }
  }

  async function handleGenerateAll() {
    setIssuingAll(true)
    try {
      const res = await generateVisitorCards({ all: true })
      message.success(`已为 ${res.queuedCount} 位启用用户入队生成卡片`)
      await refreshCards(cardsPage, queryFilter)
    } catch (cause) {
      message.error(cause instanceof Error ? cause.message : '批量入队失败')
    } finally {
      setIssuingAll(false)
    }
  }

  const columns: ColumnsType<VisitorCardRecord> = [
    {
      title: '用户',
      key: 'user',
      render: (_, record) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text strong>{record.displayName || record.username}</Typography.Text>
          <Typography.Text type="secondary">@{record.username}</Typography.Text>
        </Space>
      ),
    },
    {
      title: '编号 / 姓名快照',
      key: 'snapshot',
      render: (_, record) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text code>{record.cardNo || '-'}</Typography.Text>
          <Typography.Text type="secondary">{record.displayNameSnapshot || '-'}</Typography.Text>
        </Space>
      ),
    },
    {
      title: '状态',
      key: 'status',
      render: (_, record) => {
        if (record.status === 'done') {
          return <Tag icon={<CheckCircleOutlined />} color="success">已生成</Tag>
        }
        if (record.status === 'pending') {
          return <Tag icon={<SyncOutlined spin />} color="processing">队列渲染中</Tag>
        }
        if (record.status === 'failed') {
          return (
            <Tooltip title={record.errorMessage || '生成失败'}>
              <Tag icon={<CloseCircleOutlined />} color="error">失败</Tag>
            </Tooltip>
          )
        }
        return <Tag icon={<ClockCircleOutlined />}>未生成</Tag>
      },
    },
    {
      title: '模板版本',
      key: 'version',
      render: (_, record) => {
        const latest = templateMeta?.version ?? 0
        if (!record.templateVersion) return <Typography.Text type="secondary">-</Typography.Text>
        const outdated = latest > 0 && record.templateVersion < latest
        return (
          <Space size={6}>
            <Tag>v{record.templateVersion}</Tag>
            {outdated && <Tag color="warning">有新模板 v{latest}</Tag>}
          </Space>
        )
      },
    },
    {
      title: '最近生成时间',
      dataIndex: 'generatedAt',
      key: 'generatedAt',
      render: (value: string | null) => formatTime(value),
    },
    {
      title: '操作',
      key: 'actions',
      render: (_, record) => (
        <Space size="small" wrap>
          <Button
            size="small"
            type="link"
            loading={issuingUserId === record.userId}
            onClick={() => void handleGenerateUser(record.userId)}
          >
            {record.status === 'done' ? '重新生成' : '生成卡片'}
          </Button>
          {record.hasPng && (
            <>
              <Button
                size="small"
                type="link"
                icon={<EyeOutlined />}
                onClick={() => setViewCard(record)}
              >
                预览
              </Button>
              <Button
                size="small"
                type="link"
                icon={<DownloadOutlined />}
                href={visitorCardFileUrl(record.userId, 'png', true, record.generatedAt ?? record.templateVersion)}
              >
                PNG
              </Button>
            </>
          )}
          {record.hasPdf && (
            <Button
              size="small"
              type="link"
              icon={<FilePdfOutlined />}
              href={visitorCardFileUrl(record.userId, 'pdf', true, record.generatedAt ?? record.templateVersion)}
            >
              PDF
            </Button>
          )}
        </Space>
      ),
    },
  ]

  return (
    <Space orientation="vertical" size={16} style={{ width: '100%' }}>
      {!rendererReady && (
        <Alert
          type="warning"
          showIcon
          title="Node 渲染服务（renderer）尚未配置"
          description="当前可以正常编辑并保存模板及浏览实时 HTML 预览；若要使用“Node 真实校对”或让后台队列生成 PNG / PDF，请在环境变量中设置 BLOG_RENDERER_URL 并启动 renderer 服务。"
        />
      )}

      <div className="visitor-card-layout">
        <Card
          title={(
            <Space>
              <span>服务端卡片模板配置</span>
              {templateMeta && <Tag color="blue">已发布 v{templateMeta.version}</Tag>}
            </Space>
          )}
          loading={loadingTemplate}
        >
          <Form layout="vertical">
            <Form.Item label="风格主题">
              <Radio.Group
                value={draft.theme}
                onChange={(e) => setDraft((prev) => ({ ...prev, theme: e.target.value as ServerCardTheme }))}
                optionType="button"
                buttonStyle="solid"
                options={[
                  { label: '冰蓝雪夜', value: 'night' },
                  { label: '晨霜白昼', value: 'dawn' },
                ]}
              />
            </Form.Item>

            <Form.Item
              label="欢迎标题模板"
              extra="必须包含 {{name}}，Node 渲染时会自动替换为每位用户的昵称，并将主姓名高亮显示"
            >
              <Input
                value={draft.titleTemplate}
                maxLength={80}
                onChange={(e) => setDraft((prev) => ({ ...prev, titleTemplate: e.target.value }))}
                placeholder="例如：欢迎来到我的博客，{{name}}"
              />
            </Form.Item>

            <Form.Item label="正文寄语">
              <Input.TextArea
                rows={4}
                value={draft.message}
                maxLength={400}
                onChange={(e) => setDraft((prev) => ({ ...prev, message: e.target.value }))}
              />
            </Form.Item>

            <Form.Item label="底部署名">
              <Input
                value={draft.signature}
                maxLength={64}
                onChange={(e) => setDraft((prev) => ({ ...prev, signature: e.target.value }))}
              />
            </Form.Item>

            <Form.Item
              label="斜向防伪水印文字"
              extra="由服务端 SVG Pattern 平铺渲染，支持 {{name}} 与 {{cardNo}} 占位符；留空则关闭水印"
            >
              <Input
                value={draft.watermarkText}
                maxLength={80}
                onChange={(e) => setDraft((prev) => ({ ...prev, watermarkText: e.target.value }))}
                placeholder="例如：WINTER BLOG · {{name}}"
              />
            </Form.Item>

            <Form.Item label="自定义背景底图">
              <Space orientation="vertical" size={8} style={{ width: '100%' }}>
                <Input
                  value={draft.backgroundUrl}
                  readOnly
                  placeholder="默认使用内置冬日雪景渐变与雪花图层"
                />
                <Space wrap>
                  <Button icon={<PictureOutlined />} onClick={() => void openMediaPicker(1)}>
                    从媒体库选择
                  </Button>
                  <Upload
                    accept="image/jpeg,image/png,image/gif,image/webp"
                    showUploadList={false}
                    customRequest={({ file, onSuccess, onError }) => {
                      if (typeof file === 'string') {
                        onError?.(new Error('无效文件'))
                        return
                      }
                      void uploadMedia(file)
                        .then((uploaded) => {
                          setDraft((prev) => ({ ...prev, backgroundUrl: uploaded.url }))
                          message.success('背景图已上传并选中')
                          onSuccess?.({})
                        })
                        .catch((cause: unknown) => {
                          const err = cause instanceof Error ? cause : new Error('上传失败')
                          onError?.(err)
                          message.error(err.message)
                        })
                    }}
                  >
                    <Button>上传新底图</Button>
                  </Upload>
                  {draft.backgroundUrl && (
                    <Button onClick={() => setDraft((prev) => ({ ...prev, backgroundUrl: '' }))}>
                      恢复内置雪景
                    </Button>
                  )}
                </Space>
              </Space>
            </Form.Item>

            <Form.Item label="预览 / 校对示例姓名">
              <Input
                value={sampleName}
                maxLength={40}
                onChange={(e) => setSampleName(e.target.value)}
                placeholder="例如：林晚晴"
              />
            </Form.Item>

            <Space wrap>
              <Button
                type="primary"
                icon={<SaveOutlined />}
                loading={savingTemplate}
                onClick={() => void handleSaveTemplate()}
              >
                保存并发布模板
              </Button>
              <Button
                icon={<CameraOutlined />}
                loading={proofing}
                disabled={!rendererReady}
                onClick={() => void handleProofRender()}
              >
                Node 真实校对 (PNG + PDF)
              </Button>
            </Space>
          </Form>
        </Card>

        <Card
          title="实时预览（与服务端同一套 HTML 模板 · A4 横版 1122×793）"
          extra={<Typography.Text type="secondary">所见即 Node 成品</Typography.Text>}
        >
          {titleValidationError || previewError ? (
            <Alert type="error" title={titleValidationError || previewError} className="visitor-card-alert" />
          ) : null}
          <div ref={previewWrapRef} className="visitor-card-iframe-wrap">
            {previewHtml ? (
              <iframe
                title="冬日访客卡片服务端模板预览"
                sandbox="allow-scripts"
                srcDoc={previewHtml}
                className="visitor-card-iframe"
                style={{
                  width: CARD_BASE_WIDTH,
                  height: CARD_BASE_HEIGHT,
                  transform: `scale(${previewScale})`,
                }}
              />
            ) : (
              <div className="visitor-card-empty">
                <Spin description="加载预览..." />
              </div>
            )}
          </div>
          <Typography.Paragraph type="secondary" style={{ marginTop: 12, marginBottom: 0 }}>
            说明：实时预览与后端 Queue Worker 调用 Node 无头浏览器渲染使用的是同一份 Go HTML 模板；保存发布新版本模板后，新注册或点击重新生成的用户会自动使用最新模板出图与导出 A4 PDF。
          </Typography.Paragraph>
        </Card>
      </div>

      <Card
        title="用户访客卡片发放与队列状态"
        extra={(
          <Space wrap>
            <Input.Search
              allowClear
              placeholder="按用户名或昵称筛选"
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              onSearch={(value) => {
                setCardsPage(1)
                setQueryFilter(value)
              }}
              style={{ width: 220 }}
            />
            <Button icon={<ReloadOutlined />} onClick={() => void refreshCards(cardsPage, queryFilter)}>
              刷新
            </Button>
            <Popconfirm
              title="全员入队生成或更新访客卡片？"
              description="会把所有启用用户推入 Redis 渲染队列，由后台 Worker 逐个调用 Node 生成最新 PNG 与 PDF。"
              onConfirm={() => void handleGenerateAll()}
            >
              <Button type="primary" loading={issuingAll} disabled={!rendererReady}>
                全员生成 / 更新
              </Button>
            </Popconfirm>
          </Space>
        )}
      >
        <Table
          rowKey="userId"
          loading={loadingCards}
          columns={columns}
          dataSource={cards}
          pagination={{
            current: cardsPage,
            pageSize: 12,
            total: cardsTotal,
            showSizeChanger: false,
            onChange: (next) => setCardsPage(next),
          }}
        />
      </Card>

      <Modal
        open={proofResult !== null}
        title={proofResult ? `Node 真实渲染校对结果（耗时 ${proofResult.costMs} ms）` : '校对结果'}
        onCancel={() => setProofResult(null)}
        width={900}
        footer={proofResult ? [
          <Button
            key="png"
            icon={<DownloadOutlined />}
            onClick={() => triggerBlobDownload(proofResult.pngDataUrl, 'visitor-card-proof.png')}
          >
            下载校对 PNG
          </Button>,
          <Button
            key="pdf"
            type="primary"
            icon={<FilePdfOutlined />}
            onClick={() =>
              triggerBlobDownload(base64ToBytes(proofResult.pdfBase64), 'visitor-card-proof-a4.pdf', 'application/pdf')
            }
          >
            下载校对 A4 PDF
          </Button>,
        ] : null}
      >
        {proofResult && (
          <img
            src={proofResult.pngDataUrl}
            alt="Node 渲染校对图片"
            style={{ width: '100%', height: 'auto', borderRadius: 8, display: 'block' }}
          />
        )}
      </Modal>

      <Modal
        open={viewCard !== null}
        title={viewCard ? `${viewCard.displayName || viewCard.username} 的访客卡片 (${viewCard.cardNo})` : '卡片预览'}
        onCancel={() => setViewCard(null)}
        width={900}
        footer={viewCard ? [
          viewCard.hasPng ? (
            <Button
              key="png"
              icon={<DownloadOutlined />}
              href={visitorCardFileUrl(viewCard.userId, 'png', true, viewCard.generatedAt ?? viewCard.templateVersion)}
            >
              下载高清 PNG
            </Button>
          ) : null,
          viewCard.hasPdf ? (
            <Button
              key="pdf"
              type="primary"
              icon={<FilePdfOutlined />}
              href={visitorCardFileUrl(viewCard.userId, 'pdf', true, viewCard.generatedAt ?? viewCard.templateVersion)}
            >
              下载 A4 打印 PDF
            </Button>
          ) : null,
        ] : null}
      >
        {viewCard && (
          <img
            src={visitorCardFileUrl(viewCard.userId, 'png', false, viewCard.generatedAt ?? viewCard.templateVersion)}
            alt="访客卡片预览"
            style={{ width: '100%', height: 'auto', borderRadius: 8, display: 'block' }}
          />
        )}
      </Modal>

      <Modal
        open={mediaOpen}
        title="从媒体库选择卡片背景底图"
        onCancel={() => setMediaOpen(false)}
        footer={null}
        width={760}
      >
        {loadingMedia ? (
          <div style={{ textAlign: 'center', padding: 36 }}><Spin /></div>
        ) : mediaItems.length === 0 ? (
          <Typography.Text type="secondary">媒体库暂无图片，请先上传一张图片。</Typography.Text>
        ) : (
          <Space orientation="vertical" size={16} style={{ width: '100%' }}>
            <div className="visitor-card-media-grid">
              {mediaItems.map((item) => (
                <button
                  key={item.id}
                  type="button"
                  className={`visitor-card-media-item${draft.backgroundUrl === item.url ? ' is-active' : ''}`}
                  onClick={() => {
                    setDraft((prev) => ({ ...prev, backgroundUrl: item.url }))
                    setMediaOpen(false)
                  }}
                >
                  <img src={item.url} alt="" />
                  <span>{item.width}×{item.height}</span>
                </button>
              ))}
            </div>
            {mediaTotal > 40 && (
              <Pagination
                current={mediaPage}
                pageSize={40}
                total={mediaTotal}
                showSizeChanger={false}
                onChange={(next) => void openMediaPicker(next)}
              />
            )}
          </Space>
        )}
      </Modal>
    </Space>
  )
}
