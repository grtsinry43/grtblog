import { useMessage } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import {
  attachAnnualAIReportStream,
  deleteAnnualAIReport,
  getAnnualReport,
  listAnnualReportYears,
  streamAnnualAIReport,
} from '../api/annual-report-api'
import { buildAnnualReportMarkdown } from '../model/markdown'

import type { AnnualAIPreferences, AnnualReportResponse } from '../model/types'

export function useAnnualReport() {
  const message = useMessage()

  const years = ref<number[]>([new Date().getFullYear()])
  const selectedYear = ref<number>(new Date().getFullYear())
  const loading = ref(false)
  const report = ref<AnnualReportResponse | null>(null)
  const loadError = ref('')

  const aiGenerating = ref(false)
  const aiStageMessage = ref('')
  const aiStreamingOpening = ref('')
  const aiError = ref('')
  const consentModalOpen = ref(false)

  let streamController: AbortController | null = null

  const aiReport = computed(() => report.value?.aiReport ?? null)
  const aiModels = computed(() => report.value?.aiModels ?? [])
  const aiAvailable = computed(() => Boolean(report.value?.aiAvailable && aiModels.value.length > 0))

  const defaultPreferences = computed<AnnualAIPreferences>(() => {
    const existing = report.value?.aiReport?.preferences
    const fallbackModelId = aiModels.value[0]?.id
    if (existing) {
      const matched = aiModels.value.some((m) => m.id === existing.modelRecordId)
      return {
        modelRecordId: matched ? existing.modelRecordId : fallbackModelId,
        tone: existing.tone,
        focuses: [...existing.focuses],
        ownerNote: existing.ownerNote,
      }
    }
    return {
      modelRecordId: fallbackModelId,
      tone: 'warm',
      focuses: ['writing', 'interaction', 'outlook'],
      ownerNote: '',
    }
  })

  function abortStream() {
    if (streamController) {
      streamController.abort()
      streamController = null
    }
  }

  async function attachRunningJob(targetYear: number, initialStage?: string, initialPartial?: string) {
    abortStream()
    aiGenerating.value = true
    aiStageMessage.value = initialStage || '后台正在生成年度总结，切页或刷新不会中断…'
    aiStreamingOpening.value = initialPartial || ''
    aiError.value = ''

    const controller = new AbortController()
    streamController = controller

    try {
      await attachAnnualAIReportStream(
        targetYear,
        {
          onStage: (_stage, msg) => {
            aiStageMessage.value = msg
          },
          onOpening: (text) => {
            aiStreamingOpening.value = text
          },
          onResult: (stored) => {
            if (report.value && report.value.year === targetYear) {
              report.value = {
                ...report.value,
                aiReport: stored,
                aiJob: undefined,
              }
            }
            message.success(`${targetYear} 年度 AI 总结已生成并保存`)
          },
          onError: (errMsg) => {
            aiError.value = errMsg
            message.error(errMsg)
          },
        },
        controller.signal,
      )
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        aiError.value = err instanceof Error ? err.message : '连接后台任务失败'
      }
    } finally {
      if (streamController === controller) {
        streamController = null
      }
      aiGenerating.value = false
      aiStageMessage.value = ''
    }
  }

  async function loadYearReport(year: number) {
    abortStream()
    aiGenerating.value = false
    aiStageMessage.value = ''
    aiStreamingOpening.value = ''
    aiError.value = ''
    loadError.value = ''
    loading.value = true

    try {
      const data = await getAnnualReport(year)
      report.value = data
      if (data.aiJob?.status === 'running') {
        void attachRunningJob(year, data.aiJob.message, data.aiJob.partial)
      }
    } catch (err) {
      loadError.value = err instanceof Error ? err.message : '加载年度总结失败'
    } finally {
      loading.value = false
    }
  }

  async function initialize() {
    loading.value = true
    try {
      const resp = await listAnnualReportYears()
      if (resp.years.length > 0) {
        years.value = resp.years
        if (!resp.years.includes(selectedYear.value)) {
          selectedYear.value = resp.years[0]!
        }
      }
    } catch {
      // 回退到默认当前年份
    }
    await loadYearReport(selectedYear.value)
  }

  async function selectYear(year: number) {
    if (year === selectedYear.value && report.value?.year === year) return
    selectedYear.value = year
    await loadYearReport(year)
  }

  function openConsentModal() {
    if (!aiAvailable.value) {
      message.warning('尚未启用 AI 或未配置可用模型，请先前往 AI 设置完成配置')
      return
    }
    consentModalOpen.value = true
  }

  async function generateAIReport(prefs: AnnualAIPreferences) {
    abortStream()
    consentModalOpen.value = false
    aiGenerating.value = true
    aiStageMessage.value = '准备生成专属年度总结…'
    aiStreamingOpening.value = ''
    aiError.value = ''

    const controller = new AbortController()
    streamController = controller
    const targetYear = selectedYear.value

    try {
      await streamAnnualAIReport(
        targetYear,
        prefs,
        {
          onStage: (_stage, msg) => {
            aiStageMessage.value = msg
          },
          onOpening: (text) => {
            aiStreamingOpening.value = text
          },
          onResult: (stored) => {
            if (report.value && report.value.year === targetYear) {
              report.value = {
                ...report.value,
                aiReport: stored,
              }
            }
            message.success(`${targetYear} 年度 AI 总结已生成并保存`)
          },
          onError: (errMsg) => {
            aiError.value = errMsg
            message.error(errMsg)
          },
        },
        controller.signal,
      )
    } catch (err) {
      if ((err as Error).name !== 'AbortError') {
        const msg = err instanceof Error ? err.message : 'AI 生成失败'
        aiError.value = msg
        message.error(msg)
      }
    } finally {
      if (streamController === controller) {
        streamController = null
      }
      aiGenerating.value = false
      aiStageMessage.value = ''
    }
  }

  async function clearAIReport() {
    const targetYear = selectedYear.value
    try {
      await deleteAnnualAIReport(targetYear)
      if (report.value && report.value.year === targetYear) {
        report.value = {
          ...report.value,
          aiReport: undefined,
        }
      }
      message.success(`已清除 ${targetYear} 年的 AI 定制报告`)
    } catch (err) {
      message.error(err instanceof Error ? err.message : '清除失败')
    }
  }

  async function copyMarkdown() {
    if (!report.value) return
    const md = buildAnnualReportMarkdown(report.value)
    try {
      await navigator.clipboard.writeText(md)
      message.success('已复制 Markdown 到剪贴板')
    } catch {
      message.error('复制失败，请检查浏览器剪贴板权限')
    }
  }

  function downloadMarkdown() {
    if (!report.value) return
    const md = buildAnnualReportMarkdown(report.value)
    const blob = new Blob([md], { type: 'text/markdown;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `annual-report-${report.value.year}.md`
    a.click()
    URL.revokeObjectURL(url)
  }

  onMounted(() => {
    void initialize()
  })

  onBeforeUnmount(() => {
    abortStream()
  })

  return {
    years,
    selectedYear,
    loading,
    report,
    loadError,
    aiReport,
    aiModels,
    aiAvailable,
    aiGenerating,
    aiStageMessage,
    aiStreamingOpening,
    aiError,
    consentModalOpen,
    defaultPreferences,
    selectYear,
    reload: () => loadYearReport(selectedYear.value),
    openConsentModal,
    generateAIReport,
    clearAIReport,
    copyMarkdown,
    downloadMarkdown,
  }
}
