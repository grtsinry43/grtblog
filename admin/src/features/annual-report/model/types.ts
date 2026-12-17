export type AnnualReportTone = 'warm' | 'analytical' | 'witty' | 'poetic'

export type AnnualReportFocus = 'writing' | 'audience' | 'interaction' | 'growth' | 'outlook'

export interface OverviewMetrics {
  articles: number
  moments: number
  thinkings: number
  pages: number
  totalWords: number
  totalPV: number
  totalUV: number
  totalComments: number
  totalLikes: number
  newFriendLinks: number
  activeDays: number
  peakPublishHour: number
  lateNightPosts: number
}

export interface YoYDelta {
  current: number
  previous: number
  diff: number
  percent?: number
}

export interface YoYComparison {
  hasPreviousYear: boolean
  previousYear: number
  articles: YoYDelta
  moments: YoYDelta
  totalWords: YoYDelta
  totalPV: YoYDelta
  totalComments: YoYDelta
}

export interface MonthlyPoint {
  month: number
  articles: number
  moments: number
  thinkings: number
  words: number
  pv: number
  uv: number
  comments: number
}

export interface HourlyPoint {
  hour: number
  count: number
}

export interface DistributionItem {
  name: string
  count: number
}

export interface ContentHighlight {
  id: number
  title: string
  shortUrl: string
  type: 'article' | 'moment'
  views: number
  likes: number
  comments: number
  words: number
  createdAt: string
}

export interface CommenterHighlight {
  nickName: string
  count: number
}

export interface DeterministicAnnualData {
  year: number
  generatedAt: string
  overview: OverviewMetrics
  yoy: YoYComparison
  monthly: MonthlyPoint[]
  hourlyRhythm: HourlyPoint[]
  topCategories: DistributionItem[]
  topColumns: DistributionItem[]
  topTags: DistributionItem[]
  topArticles: ContentHighlight[]
  topMoments: ContentHighlight[]
  longestArticle?: ContentHighlight
  mostActiveMonth: number
  topCommenters: CommenterHighlight[]
}

export interface AnnualAIModelOption {
  id: number
  name: string
  modelId: string
  providerName: string
}

export interface AnnualAIPreferences {
  modelRecordId?: number
  tone: AnnualReportTone
  focuses: AnnualReportFocus[]
  ownerNote: string
}

export interface AIHighlightNote {
  title: string
  note: string
}

export interface AnnualAIReportResult {
  yearKeywords: string[]
  opening: string
  writingNarrative: string
  themeEvolution: string
  audienceResonance: string
  highlights: AIHighlightNote[]
  nextYearOutlook: string[]
  closing: string
}

export interface AnnualAIJobStatus {
  status: 'idle' | 'running' | 'completed' | 'failed'
  stage?: string
  message?: string
  partial?: string
  error?: string
}

export interface StoredAnnualAIReport {
  year: number
  preferences: AnnualAIPreferences
  report: AnnualAIReportResult
  modelId: string
  providerName: string
  dataSnapshotAt: string
  updatedAt: string
}

export interface AnnualReportResponse {
  year: number
  aiAvailable: boolean
  aiModels: AnnualAIModelOption[]
  data: DeterministicAnnualData
  aiReport?: StoredAnnualAIReport
  aiJob?: AnnualAIJobStatus
}

export interface AnnualReportYearsResponse {
  years: number[]
}

export const TONE_OPTIONS: { value: AnnualReportTone; label: string; description: string }[] = [
  { value: 'warm', label: '温暖真诚', description: '独立博客创作者的人情味，结合数据娓娓道来' },
  { value: 'analytical', label: '冷静复盘', description: '数据驱动、克制理性，侧重运营洞察与判断' },
  { value: 'witty', label: '轻松幽默', description: '像老友聊天般轻松自嘲，但不失真实数据支撑' },
  { value: 'poetic', label: '散文留白', description: '温润有画面感，像写给一年时光的回顾信' },
]

export const FOCUS_OPTIONS: { value: AnnualReportFocus; label: string }[] = [
  { value: 'writing', label: '创作节奏与内容演化' },
  { value: 'audience', label: '读者流量与阅读趋势' },
  { value: 'interaction', label: '评论区共鸣与互动' },
  { value: 'growth', label: '个人成长与主题聚焦' },
  { value: 'outlook', label: '来年创作方向建议' },
]
