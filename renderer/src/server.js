import fs from 'node:fs'
import express from 'express'
import puppeteer from 'puppeteer-core'

const PORT = Number(process.env.PORT || 3002)
const HOST = process.env.HOST || '127.0.0.1'
const MAX_CONCURRENT = Math.max(1, Number(process.env.RENDERER_CONCURRENCY || 2))
const RENDER_TIMEOUT_MS = Math.max(5000, Number(process.env.RENDERER_TIMEOUT_MS || 15000))

const CHROME_CANDIDATES = [
  process.env.PUPPETEER_EXECUTABLE_PATH,
  '/usr/bin/chromium-browser',
  '/usr/bin/chromium',
  '/usr/bin/google-chrome-stable',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
].filter(Boolean)

function resolveChromePath() {
  return CHROME_CANDIDATES.find(candidate => fs.existsSync(candidate))
}

let browser = null
let browserLaunching = null

async function getBrowser() {
  if (browser && browser.isConnected()) return browser
  if (browserLaunching) return browserLaunching
  const executablePath = resolveChromePath()
  if (!executablePath) {
    throw new Error('未找到可用的 Chromium / Chrome 可执行文件')
  }
  browserLaunching = puppeteer.launch({
    executablePath,
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
  })
  try {
    browser = await browserLaunching
    browser.on('disconnected', () => { browser = null })
    return browser
  } finally {
    browserLaunching = null
  }
}

let activeCount = 0
const waiters = []

function withRenderSlot(task) {
  return new Promise((resolve, reject) => {
    const run = async () => {
      activeCount += 1
      try {
        resolve(await task())
      } catch (err) {
        reject(err)
      } finally {
        activeCount -= 1
        const next = waiters.shift()
        if (next) next()
      }
    }
    if (activeCount < MAX_CONCURRENT) {
      void run()
    } else {
      waiters.push(run)
    }
  })
}

const app = express()
app.use(express.json({ limit: '16mb' }))

app.get('/health', (_req, res) => {
  const executablePath = resolveChromePath()
  if (!executablePath) {
    res.status(503).json({ status: 'unavailable', error: 'missing chromium' })
    return
  }
  res.json({ status: 'ok', active: activeCount, queued: waiters.length })
})

app.post('/render-card', async (req, res) => {
  const {
    html,
    width = 1122,
    height = 793,
    deviceScaleFactor = 2,
    needPng = true,
    needPdf = true,
  } = req.body ?? {}

  if (typeof html !== 'string' || !html.trim()) {
    res.status(400).json({ code: 1, message: '缺少 html 内容' })
    return
  }
  const w = Math.min(2400, Math.max(320, Number(width) || 1122))
  const h = Math.min(2400, Math.max(240, Number(height) || 793))
  const dpr = Math.min(3, Math.max(1, Number(deviceScaleFactor) || 2))

  const startedAt = Date.now()
  try {
    const data = await withRenderSlot(async () => {
      const instance = await getBrowser()
      const page = await instance.newPage()
      try {
        // 阻断外部网络与本地 file:// 访问，仅放行 setContent 和内联 data:/blob: 资源。
        await page.setRequestInterception(true)
        page.on('request', (request) => {
          const url = request.url()
          if (url === 'about:blank' || url.startsWith('data:') || url.startsWith('blob:')) {
            void request.continue()
          } else {
            void request.abort()
          }
        })

        await page.setViewport({ width: w, height: h, deviceScaleFactor: dpr })
        await page.setContent(html, { waitUntil: 'load', timeout: RENDER_TIMEOUT_MS })
        await page.waitForFunction(
          () => window.__CARD_READY__ === true,
          { timeout: RENDER_TIMEOUT_MS },
        ).catch(() => undefined)

        let pngBase64 = null
        if (needPng) {
          pngBase64 = await page.screenshot({ type: 'png', encoding: 'base64' })
        }

        let pdfBase64 = null
        if (needPdf) {
          await page.emulateMediaType('screen')
          const useA4 = w === 1122 && h === 793
          const pdfBytes = await page.pdf({
            ...(useA4 ? { format: 'A4', landscape: true } : { width: `${w}px`, height: `${h}px` }),
            printBackground: true,
            pageRanges: '1',
            margin: { top: '0', right: '0', bottom: '0', left: '0' },
          })
          pdfBase64 = Buffer.from(pdfBytes).toString('base64')
        }

        return {
          png_base64: pngBase64,
          pdf_base64: pdfBase64,
          cost_ms: Date.now() - startedAt,
        }
      } finally {
        if (!page.isClosed()) await page.close().catch(() => undefined)
      }
    })

    res.json({ code: 0, message: 'ok', data })
  } catch (err) {
    console.error('render-card failed:', err)
    res.status(500).json({ code: 1, message: err instanceof Error ? err.message : '渲染失败' })
  }
})

const server = app.listen(PORT, HOST, () => {
  console.log(`renderer listening on http://${HOST}:${PORT}`)
})

async function shutdown() {
  server.close()
  if (browser) await browser.close().catch(() => undefined)
  process.exit(0)
}

process.on('SIGINT', () => { void shutdown() })
process.on('SIGTERM', () => { void shutdown() })
