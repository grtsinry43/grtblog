import type { AnnualReportResponse, YoYDelta } from './types'

function formatNumber(n: number): string {
  return n.toLocaleString('zh-CN')
}

function formatYoY(delta: YoYDelta): string {
  const sign = delta.diff > 0 ? '+' : ''
  if (typeof delta.percent === 'number') {
    const pctSign = delta.percent > 0 ? '+' : ''
    return `${sign}${formatNumber(delta.diff)} (${pctSign}${delta.percent}%)`
  }
  return `${sign}${formatNumber(delta.diff)}`
}

export function buildAnnualReportMarkdown(resp: AnnualReportResponse): string {
  const { year, data, aiReport } = resp
  const { overview, yoy } = data
  const lines: string[] = []

  lines.push(`# ${year} 年度博客运营总结`)
  lines.push('')

  if (aiReport?.report) {
    const ai = aiReport.report
    if (ai.yearKeywords.length > 0) {
      lines.push(`> 年度关键词：${ai.yearKeywords.join(' · ')}`)
      lines.push('')
    }
    if (ai.opening) {
      lines.push(ai.opening)
      lines.push('')
    }
  }

  lines.push('## 一、年度核心数据')
  lines.push('')
  lines.push(`- **创作产出**：文章 ${formatNumber(overview.articles)} 篇、手记 ${formatNumber(overview.moments)} 篇、思考 ${formatNumber(overview.thinkings)} 条、独立页面 ${formatNumber(overview.pages)} 个`)
  lines.push(`- **创作体量**：全年累计 ${formatNumber(overview.totalWords)} 字，活跃创作 ${formatNumber(overview.activeDays)} 天`)
  if (data.mostActiveMonth > 0) {
    lines.push(`- **最高产月份**：${data.mostActiveMonth} 月`)
  }
  if (overview.peakPublishHour >= 0) {
    lines.push(`- **写作节律**：最高频时段 ${String(overview.peakPublishHour).padStart(2, '0')}:00，深夜创作（23:00–04:59）${formatNumber(overview.lateNightPosts)} 次`)
  }
  lines.push(`- **阅读与互动**：全年 PV ${formatNumber(overview.totalPV)} / UV ${formatNumber(overview.totalUV)}，收到评论 ${formatNumber(overview.totalComments)} 条，获赞 ${formatNumber(overview.totalLikes)} 次，新增友链 ${formatNumber(overview.newFriendLinks)} 个`)

  if (yoy.hasPreviousYear) {
    lines.push(`- **对比 ${yoy.previousYear} 年**：文章 ${formatYoY(yoy.articles)}、总字数 ${formatYoY(yoy.totalWords)}、PV ${formatYoY(yoy.totalPV)}、评论 ${formatYoY(yoy.totalComments)}`)
  }
  lines.push('')

  if (data.topArticles.length > 0) {
    lines.push('## 二、年度热门文章')
    lines.push('')
    data.topArticles.forEach((item, idx) => {
      lines.push(`${idx + 1}. 《${item.title}》 — ${formatNumber(item.views)} 阅读 · ${formatNumber(item.likes)} 赞 · ${formatNumber(item.comments)} 评论`)
    })
    lines.push('')
  }

  if (data.longestArticle) {
    lines.push(`> 年度最长文章：《${data.longestArticle.title}》（${formatNumber(data.longestArticle.words)} 字）`)
    lines.push('')
  }

  if (data.topTags.length > 0) {
    lines.push('## 三、高频标签与内容版图')
    lines.push('')
    lines.push(data.topTags.map((t) => `#${t.name} (${t.count})`).join(' · '))
    lines.push('')
  }

  if (data.topCommenters.length > 0) {
    lines.push('## 四、年度活跃读者')
    lines.push('')
    lines.push(data.topCommenters.map((c) => `${c.nickName} (${c.count} 条)`).join('、'))
    lines.push('')
  }

  if (aiReport?.report) {
    const ai = aiReport.report
    lines.push('## 五、AI 定制年度复盘')
    lines.push('')
    if (ai.writingNarrative) {
      lines.push('### 创作节奏与年度复盘')
      lines.push('')
      lines.push(ai.writingNarrative)
      lines.push('')
    }
    if (ai.themeEvolution) {
      lines.push('### 内容版图与主题演化')
      lines.push('')
      lines.push(ai.themeEvolution)
      lines.push('')
    }
    if (ai.audienceResonance) {
      lines.push('### 读者共鸣与社区温度')
      lines.push('')
      lines.push(ai.audienceResonance)
      lines.push('')
    }
    if (ai.highlights.length > 0) {
      lines.push('### 年度高光时刻')
      lines.push('')
      for (const h of ai.highlights) {
        lines.push(`- **${h.title}**：${h.note}`)
      }
      lines.push('')
    }
    if (ai.nextYearOutlook.length > 0) {
      lines.push('### 来年展望')
      lines.push('')
      for (const item of ai.nextYearOutlook) {
        lines.push(`- ${item}`)
      }
      lines.push('')
    }
    if (ai.closing) {
      lines.push(`---`)
      lines.push('')
      lines.push(`*${ai.closing}*`)
      lines.push('')
    }
  }

  return lines.join('\n').trim() + '\n'
}
