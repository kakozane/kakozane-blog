export type ServerCardTheme = 'night' | 'dawn'

export interface VisitorCardTemplate {
  id: number
  titleTemplate: string
  message: string
  signature: string
  theme: ServerCardTheme
  watermarkText: string
  backgroundUrl: string
  version: number
  updatedAt: string
}

export interface VisitorCardTemplateInput {
  titleTemplate: string
  message: string
  signature: string
  theme: ServerCardTheme
  watermarkText: string
  backgroundUrl: string
}

export interface VisitorCardProofInput extends VisitorCardTemplateInput {
  sampleName: string
}

export interface VisitorCardProofResult {
  pngDataUrl: string
  pdfBase64: string
  costMs: number
}

export interface VisitorCardRecord {
  id: number
  userId: number
  username: string
  displayName: string
  templateVersion: number
  cardNo: string
  displayNameSnapshot: string
  status: 'unissued' | 'pending' | 'done' | 'failed'
  hasPng: boolean
  hasPdf: boolean
  errorMessage: string
  generatedAt: string | null
  updatedAt: string | null
}

export interface VisitorCardList {
  items: VisitorCardRecord[]
  total: number
  page: number
  pageSize: number
}
