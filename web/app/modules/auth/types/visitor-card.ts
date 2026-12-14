export interface VisitorCard {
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

export interface MyVisitorCardState {
  issued: boolean
  latestTemplateVersion: number
  needsRefresh: boolean
  card: VisitorCard | null
}
