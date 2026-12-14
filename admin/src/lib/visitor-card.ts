// 访客卡片的 Canvas 绘制与导出：坐标按 1600×1000 设计稿书写，实际输出放大 1.5 倍保证打印清晰。
export const CARD_WIDTH = 1600
export const CARD_HEIGHT = 1000
const OUTPUT_SCALE = 1.5

const SERIF = '"Songti SC", "Noto Serif SC", "Source Han Serif SC", STSong, serif'
const SANS = '"PingFang SC", "Microsoft YaHei", "Noto Sans SC", system-ui, sans-serif'

export type VisitorCardTheme = 'night' | 'dawn'

export type VisitorCardContent = {
  name: string
  visitorNo: number
  message: string
  signature: string
  date: string
  theme: VisitorCardTheme
  background: ImageBitmap | null
}

type Palette = {
  sky: [string, string, string]
  mountainFar: string
  mountainNear: string
  ground: [string, string]
  tree: string
  text: string
  textMuted: string
  accent: string
  panelFill: string
  panelStroke: string
}

const PALETTES: Record<VisitorCardTheme, Palette> = {
  night: {
    sky: ['#081630', '#1a3760', '#47719a'],
    mountainFar: '#2c4b72', mountainNear: '#1d3657',
    ground: ['#e8f1fb', '#b9cde3'], tree: '#16304a',
    text: '#ffffff', textMuted: 'rgba(226, 238, 255, 0.82)', accent: '#a8d8ff',
    panelFill: 'rgba(255, 255, 255, 0.12)', panelStroke: 'rgba(255, 255, 255, 0.42)',
  },
  dawn: {
    sky: ['#9fc2e4', '#d9e8f4', '#fbefe7'],
    mountainFar: '#a9bfd6', mountainNear: '#8aa6c3',
    ground: ['#ffffff', '#dbe7f2'], tree: '#3e5d78',
    text: '#14304f', textMuted: 'rgba(20, 48, 79, 0.72)', accent: '#2f74b5',
    panelFill: 'rgba(255, 255, 255, 0.5)', panelStroke: 'rgba(255, 255, 255, 0.92)',
  },
}

const PANEL = { x: 250, y: 170, width: 1100, height: 660, radius: 36 }

export function drawVisitorCard(canvas: HTMLCanvasElement, content: VisitorCardContent): void {
  canvas.width = CARD_WIDTH * OUTPUT_SCALE
  canvas.height = CARD_HEIGHT * OUTPUT_SCALE
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('当前浏览器不支持 Canvas')
  ctx.setTransform(OUTPUT_SCALE, 0, 0, OUTPUT_SCALE, 0, 0)
  // 同一访客每次生成的雪花分布一致，不同访客各不相同。
  const random = seededRandom(hashString(`${content.visitorNo}:${content.name}`))
  // 自定义背景沿用雪夜的浅色文字，并叠加深色遮罩保证可读。
  const palette = PALETTES[content.background ? 'night' : content.theme]

  if (content.background) drawImageBackground(ctx, content.background)
  else drawScenery(ctx, palette, content.theme, random)
  drawSnow(ctx, random)
  drawGlassPanel(ctx, canvas, palette)
  drawPanelText(ctx, content, palette)
}

function drawImageBackground(ctx: CanvasRenderingContext2D, image: ImageBitmap) {
  const scale = Math.max(CARD_WIDTH / image.width, CARD_HEIGHT / image.height)
  const width = image.width * scale
  const height = image.height * scale
  ctx.drawImage(image, (CARD_WIDTH - width) / 2, (CARD_HEIGHT - height) / 2, width, height)
  const overlay = ctx.createLinearGradient(0, 0, 0, CARD_HEIGHT)
  overlay.addColorStop(0, 'rgba(8, 22, 48, 0.55)')
  overlay.addColorStop(1, 'rgba(8, 22, 48, 0.3)')
  ctx.fillStyle = overlay
  ctx.fillRect(0, 0, CARD_WIDTH, CARD_HEIGHT)
}

function drawScenery(ctx: CanvasRenderingContext2D, palette: Palette, theme: VisitorCardTheme, random: () => number) {
  const sky = ctx.createLinearGradient(0, 0, 0, CARD_HEIGHT * 0.8)
  sky.addColorStop(0, palette.sky[0])
  sky.addColorStop(0.55, palette.sky[1])
  sky.addColorStop(1, palette.sky[2])
  ctx.fillStyle = sky
  ctx.fillRect(0, 0, CARD_WIDTH, CARD_HEIGHT)

  if (theme === 'night') {
    for (let i = 0; i < 120; i += 1) {
      ctx.fillStyle = `rgba(255, 255, 255, ${0.25 + random() * 0.6})`
      ctx.beginPath()
      ctx.arc(random() * CARD_WIDTH, random() * CARD_HEIGHT * 0.5, 0.5 + random() * 1.3, 0, Math.PI * 2)
      ctx.fill()
    }
    drawAurora(ctx)
    drawGlow(ctx, 1330, 150, 200, 'rgba(220, 236, 255, 0.35)')
    ctx.fillStyle = '#f4f8ff'
    ctx.beginPath()
    ctx.arc(1330, 150, 54, 0, Math.PI * 2)
    ctx.fill()
  } else {
    drawGlow(ctx, 330, 560, 520, 'rgba(255, 214, 196, 0.75)')
    drawGlow(ctx, 330, 560, 140, 'rgba(255, 244, 230, 0.9)')
  }

  drawMountains(ctx, 600, 230, palette.mountainFar, random)
  drawMountains(ctx, 700, 170, palette.mountainNear, random)

  const ground = ctx.createLinearGradient(0, 780, 0, CARD_HEIGHT)
  ground.addColorStop(0, palette.ground[0])
  ground.addColorStop(1, palette.ground[1])
  ctx.fillStyle = ground
  ctx.beginPath()
  ctx.moveTo(0, 830)
  ctx.bezierCurveTo(360, 760, 620, 860, 900, 815)
  ctx.bezierCurveTo(1180, 770, 1400, 800, CARD_WIDTH, 760)
  ctx.lineTo(CARD_WIDTH, CARD_HEIGHT)
  ctx.lineTo(0, CARD_HEIGHT)
  ctx.closePath()
  ctx.fill()

  const trees: Array<[number, number, number]> = [
    [70, 850, 300], [165, 835, 220], [240, 845, 160], [30, 880, 180],
    [1390, 805, 200], [1470, 790, 290], [1560, 800, 230], [1330, 815, 140],
  ]
  for (const [x, baseY, height] of trees) drawPineTree(ctx, x, baseY, height, palette.tree)
}

function drawGlow(ctx: CanvasRenderingContext2D, x: number, y: number, radius: number, color: string) {
  const glow = ctx.createRadialGradient(x, y, 0, x, y, radius)
  glow.addColorStop(0, color)
  glow.addColorStop(1, 'rgba(255, 255, 255, 0)')
  ctx.fillStyle = glow
  ctx.fillRect(x - radius, y - radius, radius * 2, radius * 2)
}

function drawAurora(ctx: CanvasRenderingContext2D) {
  ctx.save()
  ctx.filter = 'blur(26px)'
  ctx.lineCap = 'round'
  const bands: Array<[number, string, number]> = [[200, 'rgba(120, 255, 214, 0.32)', 70], [270, 'rgba(140, 190, 255, 0.28)', 50]]
  for (const [y, color, width] of bands) {
    ctx.strokeStyle = color
    ctx.lineWidth = width
    ctx.beginPath()
    ctx.moveTo(-100, y + 80)
    ctx.bezierCurveTo(400, y - 120, 800, y + 140, 1200, y - 40)
    ctx.bezierCurveTo(1400, y - 110, 1600, y, 1720, y - 60)
    ctx.stroke()
  }
  ctx.restore()
}

function drawMountains(ctx: CanvasRenderingContext2D, baseY: number, amplitude: number, color: string, random: () => number) {
  const points: Array<[number, number]> = [[-60, baseY + 120]]
  for (let x = -60; x <= CARD_WIDTH + 200; x += 180 + random() * 140) {
    points.push([x + 90, baseY - amplitude * (0.45 + random() * 0.55)])
    points.push([x + 200, baseY + random() * 60])
  }
  ctx.fillStyle = color
  ctx.beginPath()
  ctx.moveTo(-60, CARD_HEIGHT)
  for (const [x, y] of points) ctx.lineTo(x, y)
  ctx.lineTo(CARD_WIDTH + 200, CARD_HEIGHT)
  ctx.closePath()
  ctx.fill()

  // 每座山峰顶部画一段带锯齿的积雪。
  ctx.fillStyle = 'rgba(255, 255, 255, 0.82)'
  for (let i = 1; i < points.length - 1; i += 2) {
    const [px, py] = points[i]
    const [lx, ly] = points[i - 1]
    const [rx, ry] = points[i + 1]
    const ratio = 0.26
    const left: [number, number] = [px + (lx - px) * ratio, py + (ly - py) * ratio]
    const right: [number, number] = [px + (rx - px) * ratio, py + (ry - py) * ratio]
    ctx.beginPath()
    ctx.moveTo(px, py)
    ctx.lineTo(...right)
    ctx.lineTo(right[0] - (right[0] - px) * 0.35, right[1] - 10)
    ctx.lineTo(px + (right[0] - px) * 0.2, right[1] + 6)
    ctx.lineTo(px - (px - left[0]) * 0.3, left[1] - 8)
    ctx.lineTo(...left)
    ctx.closePath()
    ctx.fill()
  }
}

function drawPineTree(ctx: CanvasRenderingContext2D, x: number, baseY: number, height: number, color: string) {
  const trunkHeight = height * 0.1
  ctx.fillStyle = '#3b2f2a'
  ctx.fillRect(x - height * 0.025, baseY - trunkHeight, height * 0.05, trunkHeight)
  const tiers = 4
  for (let i = 0; i < tiers; i += 1) {
    const tierBottom = baseY - trunkHeight - i * height * 0.2
    const tierTop = tierBottom - height * 0.34
    const half = height * (0.3 - i * 0.055)
    ctx.fillStyle = color
    ctx.beginPath()
    ctx.moveTo(x, tierTop)
    ctx.lineTo(x + half, tierBottom)
    ctx.lineTo(x - half, tierBottom)
    ctx.closePath()
    ctx.fill()
    // 积雪覆盖在每层枝叶的上半部分。
    const snowDepth = 0.45
    const snowY = tierTop + (tierBottom - tierTop) * snowDepth
    const snowHalf = half * snowDepth
    ctx.fillStyle = 'rgba(255, 255, 255, 0.9)'
    ctx.beginPath()
    ctx.moveTo(x, tierTop)
    ctx.lineTo(x + snowHalf, snowY)
    ctx.quadraticCurveTo(x + snowHalf * 0.5, snowY - 8, x + snowHalf * 0.2, snowY + 4)
    ctx.quadraticCurveTo(x - snowHalf * 0.3, snowY - 6, x - snowHalf, snowY)
    ctx.closePath()
    ctx.fill()
  }
}

function drawSnow(ctx: CanvasRenderingContext2D, random: () => number) {
  for (let i = 0; i < 260; i += 1) {
    ctx.fillStyle = `rgba(255, 255, 255, ${0.35 + random() * 0.6})`
    ctx.beginPath()
    ctx.arc(random() * CARD_WIDTH, random() * CARD_HEIGHT, 0.8 + random() * 3, 0, Math.PI * 2)
    ctx.fill()
  }
  // 大雪花避开卡片区域，免得在毛玻璃后糊成光斑干扰文字。
  for (let drawn = 0; drawn < 16;) {
    const x = random() * CARD_WIDTH
    const y = random() * CARD_HEIGHT
    const size = 10 + random() * 18
    const alpha = 0.45 + random() * 0.35
    const rotation = random() * Math.PI
    if (x > PANEL.x - size && x < PANEL.x + PANEL.width + size && y > PANEL.y - size && y < PANEL.y + PANEL.height + size) continue
    drawCrystal(ctx, x, y, size, `rgba(255, 255, 255, ${alpha})`, rotation)
    drawn += 1
  }
}

function drawCrystal(ctx: CanvasRenderingContext2D, x: number, y: number, size: number, color: string, rotation = 0) {
  ctx.save()
  ctx.translate(x, y)
  ctx.rotate(rotation)
  ctx.strokeStyle = color
  ctx.lineWidth = Math.max(1.2, size / 9)
  ctx.lineCap = 'round'
  for (let i = 0; i < 6; i += 1) {
    ctx.rotate(Math.PI / 3)
    ctx.beginPath()
    ctx.moveTo(0, 0)
    ctx.lineTo(0, -size)
    ctx.moveTo(0, -size * 0.55)
    ctx.lineTo(size * 0.25, -size * 0.8)
    ctx.moveTo(0, -size * 0.55)
    ctx.lineTo(-size * 0.25, -size * 0.8)
    ctx.stroke()
  }
  ctx.restore()
}

function panelPath(ctx: CanvasRenderingContext2D) {
  ctx.beginPath()
  ctx.roundRect(PANEL.x, PANEL.y, PANEL.width, PANEL.height, PANEL.radius)
}

function drawGlassPanel(ctx: CanvasRenderingContext2D, canvas: HTMLCanvasElement, palette: Palette) {
  // 先把当前画面模糊后裁进卡片，模拟毛玻璃；不支持 filter 的浏览器只保留半透明底色。
  const backdrop = document.createElement('canvas')
  backdrop.width = canvas.width
  backdrop.height = canvas.height
  backdrop.getContext('2d')?.drawImage(canvas, 0, 0)
  ctx.save()
  panelPath(ctx)
  ctx.clip()
  ctx.filter = 'blur(22px)'
  ctx.drawImage(backdrop, 0, 0, CARD_WIDTH, CARD_HEIGHT)
  ctx.restore()

  ctx.save()
  ctx.shadowColor = 'rgba(8, 22, 48, 0.28)'
  ctx.shadowBlur = 60
  ctx.shadowOffsetY = 24
  ctx.fillStyle = palette.panelFill
  panelPath(ctx)
  ctx.fill()
  ctx.restore()

  const sheen = ctx.createLinearGradient(0, PANEL.y, 0, PANEL.y + PANEL.height)
  sheen.addColorStop(0, 'rgba(255, 255, 255, 0.18)')
  sheen.addColorStop(0.4, 'rgba(255, 255, 255, 0)')
  ctx.fillStyle = sheen
  panelPath(ctx)
  ctx.fill()
  ctx.strokeStyle = palette.panelStroke
  ctx.lineWidth = 2
  panelPath(ctx)
  ctx.stroke()
}

function drawPanelText(ctx: CanvasRenderingContext2D, content: VisitorCardContent, palette: Palette) {
  const centerX = PANEL.x + PANEL.width / 2
  const left = PANEL.x + 72
  const right = PANEL.x + PANEL.width - 72
  ctx.textBaseline = 'alphabetic'

  drawCrystal(ctx, left + 14, 258, 14, palette.accent)
  ctx.fillStyle = palette.textMuted
  ctx.font = `600 22px ${SANS}`
  drawSpacedText(ctx, 'WINTER VISITOR CARD', left + 44, 266, 4, 'left')
  drawSpacedText(ctx, `No. ${String(content.visitorNo).padStart(6, '0')}`, right, 266, 3, 'right')

  // 标题“欢迎，某某”整体居中，名字使用强调色；过长时逐级缩小字号。
  const prefix = '欢迎，'
  let size = 96
  let prefixWidth = 0
  let nameWidth = 0
  for (; size >= 44; size -= 4) {
    ctx.font = `700 ${size}px ${SERIF}`
    prefixWidth = ctx.measureText(prefix).width
    nameWidth = ctx.measureText(content.name).width
    if (prefixWidth + nameWidth <= PANEL.width - 160) break
  }
  const name = fitText(ctx, content.name, PANEL.width - 160 - prefixWidth)
  nameWidth = ctx.measureText(name).width
  const titleX = centerX - (prefixWidth + nameWidth) / 2
  ctx.textAlign = 'left'
  ctx.fillStyle = palette.text
  ctx.fillText(prefix, titleX, 420)
  ctx.fillStyle = palette.accent
  ctx.fillText(name, titleX + prefixWidth, 420)

  ctx.strokeStyle = palette.accent
  ctx.globalAlpha = 0.6
  ctx.lineWidth = 2
  ctx.beginPath()
  ctx.moveTo(centerX - 200, 478)
  ctx.lineTo(centerX - 34, 478)
  ctx.moveTo(centerX + 34, 478)
  ctx.lineTo(centerX + 200, 478)
  ctx.stroke()
  ctx.globalAlpha = 1
  drawCrystal(ctx, centerX, 478, 14, palette.accent)

  ctx.fillStyle = palette.textMuted
  ctx.font = `400 36px ${SANS}`
  ctx.textAlign = 'center'
  const lines = wrapText(ctx, content.message.trim(), PANEL.width - 200, 3)
  lines.forEach((line, index) => ctx.fillText(line, centerX, 560 + index * 60))

  ctx.font = `400 26px ${SANS}`
  ctx.fillStyle = palette.textMuted
  ctx.textAlign = 'left'
  if (content.signature.trim()) ctx.fillText(fitText(ctx, `— ${content.signature.trim()}`, PANEL.width / 2 - 80), left, 770)
  ctx.textAlign = 'right'
  ctx.fillText(content.date, right, 770)
}

function drawSpacedText(ctx: CanvasRenderingContext2D, text: string, x: number, y: number, spacing: number, align: 'left' | 'right') {
  const chars = [...text]
  const total = chars.reduce((width, char) => width + ctx.measureText(char).width, 0) + spacing * (chars.length - 1)
  let cursor = align === 'left' ? x : x - total
  ctx.textAlign = 'left'
  for (const char of chars) {
    ctx.fillText(char, cursor, y)
    cursor += ctx.measureText(char).width + spacing
  }
}

function fitText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string {
  if (ctx.measureText(text).width <= maxWidth) return text
  const chars = [...text]
  while (chars.length > 0 && ctx.measureText(`${chars.join('')}…`).width > maxWidth) chars.pop()
  return `${chars.join('')}…`
}

const CLOSING_PUNCTUATION = /^[，。、！？；：）》」』’”…,.!?;:)]$/u

// 中文按字断行，英文与数字按词断行，收尾标点不放行首；超出行数时末行加省略号。
export function wrapText(ctx: Pick<CanvasRenderingContext2D, 'measureText'>, text: string, maxWidth: number, maxLines: number): string[] {
  const lines: string[] = []
  for (const paragraph of text.split(/\r?\n/)) {
    const tokens = paragraph.match(/[A-Za-z0-9'’.,!?-]+|\s+|./gu) ?? ['']
    let line = ''
    for (const token of tokens) {
      const candidate = line + token
      if (ctx.measureText(candidate).width <= maxWidth || line === '' || CLOSING_PUNCTUATION.test(token)) {
        line = candidate
        continue
      }
      lines.push(line.trimEnd())
      line = token.trimStart()
    }
    lines.push(line)
  }
  if (lines.length <= maxLines) return lines
  const visible = lines.slice(0, maxLines)
  const last = [...visible[maxLines - 1]]
  while (last.length > 0 && ctx.measureText(`${last.join('')}…`).width > maxWidth) last.pop()
  visible[maxLines - 1] = `${last.join('')}…`
  return visible
}

function hashString(value: string): number {
  let hash = 2166136261
  for (let i = 0; i < value.length; i += 1) {
    hash ^= value.charCodeAt(i)
    hash = Math.imul(hash, 16777619)
  }
  return hash >>> 0
}

function seededRandom(seed: number): () => number {
  let state = seed
  return () => {
    state = (state + 0x6d2b79f5) >>> 0
    let t = state
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

export function downloadCardPng(canvas: HTMLCanvasElement, filename: string): Promise<void> {
  return new Promise((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (!blob) { reject(new Error('图片导出失败')); return }
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = filename
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 0)
      resolve()
    }, 'image/png')
  })
}

// PDF 页面与卡片同比例（800×500pt），用 JPEG 嵌入以控制文件体积；jsPDF 按需加载不进首屏包。
export async function downloadCardPdf(canvas: HTMLCanvasElement, filename: string, title: string): Promise<void> {
  const { jsPDF } = await import('jspdf')
  const width = CARD_WIDTH / 2
  const height = CARD_HEIGHT / 2
  const pdf = new jsPDF({ orientation: 'landscape', unit: 'pt', format: [width, height], compress: true })
  pdf.setProperties({ title })
  pdf.addImage(canvas.toDataURL('image/jpeg', 0.95), 'JPEG', 0, 0, width, height)
  pdf.save(filename)
}
