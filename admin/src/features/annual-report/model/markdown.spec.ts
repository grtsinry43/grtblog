import { describe, expect, it } from 'vitest'

import { buildAnnualReportMarkdown } from './markdown'

import type { AnnualReportResponse } from './types'

function createBaseResponse(): AnnualReportResponse {
  return {
    year: 2026,
    aiAvailable: true,
    aiModels: [],
    data: {
      year: 2026,
      generatedAt: '2026-12-17T00:00:00Z',
      overview: {
        articles: 18,
        moments: 12,
        thinkings: 40,
        pages: 2,
        totalWords: 68500,
        totalPV: 24500,
        totalUV: 9200,
        totalComments: 135,
        totalLikes: 420,
        newFriendLinks: 6,
        activeDays: 52,
        peakPublishHour: 23,
        lateNightPosts: 15,
      },
      yoy: {
        hasPreviousYear: true,
        previousYear: 2025,
        articles: { current: 18, previous: 12, diff: 6, percent: 50 },
        moments: { current: 12, previous: 10, diff: 2, percent: 20 },
        totalWords: { current: 68500, previous: 50000, diff: 18500, percent: 37 },
        totalPV: { current: 24500, previous: 20000, diff: 4500, percent: 22.5 },
        totalComments: { current: 135, previous: 150, diff: -15, percent: -10 },
      },
      monthly: [],
      hourlyRhythm: [],
      topCategories: [{ name: '工程实践', count: 10 }],
      topColumns: [{ name: '生活随笔', count: 6 }],
      topTags: [
        { name: 'Go', count: 9 },
        { name: 'Vue', count: 6 },
      ],
      topArticles: [
        {
          id: 1,
          title: '静态先行博客架构设计',
          shortUrl: 'static-first-blog',
          type: 'article',
          views: 5200,
          likes: 88,
          comments: 24,
          words: 6200,
          createdAt: '2026-08-15T10:00:00Z',
        },
      ],
      topMoments: [],
      longestArticle: {
        id: 1,
        title: '静态先行博客架构设计',
        shortUrl: 'static-first-blog',
        type: 'article',
        views: 5200,
        likes: 88,
        comments: 24,
        words: 6200,
        createdAt: '2026-08-15T10:00:00Z',
      },
      mostActiveMonth: 8,
      topCommenters: [{ nickName: 'Alice', count: 18 }],
    },
  }
}

describe('buildAnnualReportMarkdown', () => {
  it('generates deterministic markdown without AI report', () => {
    const md = buildAnnualReportMarkdown(createBaseResponse())

    expect(md).toContain('# 2026 年度博客运营总结')
    expect(md).toContain('文章 18 篇')
    expect(md).toContain('最高频时段 23:00')
    expect(md).toContain('对比 2025 年')
    expect(md).toContain('《静态先行博客架构设计》')
    expect(md).toContain('#Go (9)')
    expect(md).toContain('Alice (18 条)')
    expect(md).not.toContain('AI 定制年度复盘')
  })

  it('includes AI narrative sections when aiReport is present', () => {
    const resp = createBaseResponse()
    resp.aiReport = {
      year: 2026,
      preferences: { tone: 'warm', focuses: ['writing'], ownerNote: '' },
      report: {
        yearKeywords: ['扎实', '静态先行', '长文回归'],
        opening: '2026 年是节奏稳定而丰盛的一年。',
        writingNarrative: '全年保持了持续深耕的节奏。',
        themeEvolution: '内容重心从零散折腾逐渐收束到架构专题。',
        audienceResonance: '读者在架构讨论中非常活跃。',
        highlights: [{ title: '八月高产期', note: '单月输出多篇长文。' }],
        nextYearOutlook: ['继续打磨系列专题'],
        closing: '愿明年继续在字里行间相逢。',
      },
      modelId: 'gpt-4o-mini',
      providerName: 'OpenAI',
      dataSnapshotAt: '2026-12-17T00:00:00Z',
      updatedAt: '2026-12-17T00:00:00Z',
    }

    const md = buildAnnualReportMarkdown(resp)

    expect(md).toContain('年度关键词：扎实 · 静态先行 · 长文回归')
    expect(md).toContain('2026 年是节奏稳定而丰盛的一年。')
    expect(md).toContain('## 五、AI 定制年度复盘')
    expect(md).toContain('内容重心从零散折腾逐渐收束到架构专题。')
    expect(md).toContain('**八月高产期**：单月输出多篇长文。')
    expect(md).toContain('*愿明年继续在字里行间相逢。*')
  })
})
