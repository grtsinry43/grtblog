<script setup lang="ts">
import chroma from 'chroma-js'
import * as echarts from 'echarts'
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'

import ChartPanel from '@/components/chart-panel/ChartPanel.vue'
import { toRefsPreferencesStore } from '@/stores'
import twc from '@/utils/tailwindColor'

import type { HourlyPoint, MonthlyPoint } from '../model/types'
import type { ECharts } from 'echarts'

defineOptions({
  name: 'AnnualRhythmCharts',
})

const props = defineProps<{
  monthly: MonthlyPoint[]
  hourlyRhythm: HourlyPoint[]
  peakPublishHour: number
  lateNightPosts: number
}>()

const { isDark, themeColor } = toRefsPreferencesStore()

const monthlyTab = ref<'creation' | 'traffic'>('creation')
const monthlyEl = ref<HTMLDivElement | null>(null)
const hourlyEl = ref<HTMLDivElement | null>(null)

let monthlyChart: ECharts | null = null
let hourlyChart: ECharts | null = null

const monthlyTabs = [
  { label: '创作产出', value: 'creation' },
  { label: '阅读与评论', value: 'traffic' },
]

function baseTooltip() {
  return {
    trigger: 'axis',
    backgroundColor: isDark.value ? twc.neutral[750] : '#fff',
    borderWidth: 1,
    borderColor: isDark.value ? twc.neutral[700] : twc.neutral[150],
    padding: 8,
    extraCssText: 'box-shadow: none;',
    textStyle: { color: isDark.value ? twc.neutral[300] : twc.neutral[600], fontSize: 12 },
  }
}

function renderMonthly() {
  if (!monthlyEl.value) return
  if (!monthlyChart) monthlyChart = echarts.init(monthlyEl.value)

  const xAxis = props.monthly.map((m) => `${m.month}月`)
  const axisColor = isDark.value ? twc.neutral[400] : twc.neutral[500]
  const splitColor = isDark.value ? twc.neutral[800] : twc.neutral[100]
  const primary = themeColor.value

  if (monthlyTab.value === 'creation') {
    monthlyChart.setOption(
      {
        tooltip: baseTooltip(),
        legend: {
          right: 0,
          top: 0,
          textStyle: { color: axisColor },
        },
        grid: { left: 12, right: 16, top: 36, bottom: 8, containLabel: true },
        xAxis: {
          type: 'category',
          data: xAxis,
          axisLabel: { color: axisColor },
          axisLine: { show: false },
          axisTick: { show: false },
        },
        yAxis: {
          type: 'value',
          minInterval: 1,
          axisLabel: { color: axisColor },
          splitLine: { lineStyle: { color: splitColor } },
        },
        series: [
          {
            name: '文章',
            type: 'bar',
            stack: 'posts',
            barMaxWidth: 20,
            itemStyle: { color: primary, borderRadius: [0, 0, 0, 0] },
            data: props.monthly.map((m) => m.articles),
          },
          {
            name: '手记',
            type: 'bar',
            stack: 'posts',
            barMaxWidth: 20,
            itemStyle: { color: chroma(primary).alpha(0.6).hex() },
            data: props.monthly.map((m) => m.moments),
          },
          {
            name: '思考',
            type: 'bar',
            stack: 'posts',
            barMaxWidth: 20,
            itemStyle: { color: chroma(primary).alpha(0.3).hex(), borderRadius: [4, 4, 0, 0] },
            data: props.monthly.map((m) => m.thinkings),
          },
        ],
      },
      true,
    )
  } else {
    monthlyChart.setOption(
      {
        tooltip: baseTooltip(),
        legend: {
          right: 0,
          top: 0,
          textStyle: { color: axisColor },
        },
        grid: { left: 12, right: 16, top: 36, bottom: 8, containLabel: true },
        xAxis: {
          type: 'category',
          data: xAxis,
          axisLabel: { color: axisColor },
          axisLine: { show: false },
          axisTick: { show: false },
        },
        yAxis: [
          {
            type: 'value',
            axisLabel: { color: axisColor },
            splitLine: { lineStyle: { color: splitColor } },
          },
          {
            type: 'value',
            minInterval: 1,
            axisLabel: { color: axisColor },
            splitLine: { show: false },
          },
        ],
        series: [
          {
            name: 'PV',
            type: 'line',
            smooth: true,
            symbolSize: 6,
            itemStyle: { color: primary },
            areaStyle: { color: chroma(primary).alpha(0.14).hex() },
            data: props.monthly.map((m) => m.pv),
          },
          {
            name: '评论',
            type: 'bar',
            yAxisIndex: 1,
            barMaxWidth: 16,
            itemStyle: { color: twc.amber[500], borderRadius: [4, 4, 0, 0] },
            data: props.monthly.map((m) => m.comments),
          },
        ],
      },
      true,
    )
  }
}

function renderHourly() {
  if (!hourlyEl.value) return
  if (!hourlyChart) hourlyChart = echarts.init(hourlyEl.value)

  const axisColor = isDark.value ? twc.neutral[400] : twc.neutral[500]
  const splitColor = isDark.value ? twc.neutral[800] : twc.neutral[100]
  const primary = themeColor.value

  hourlyChart.setOption(
    {
      tooltip: baseTooltip(),
      grid: { left: 10, right: 12, top: 24, bottom: 8, containLabel: true },
      xAxis: {
        type: 'category',
        data: props.hourlyRhythm.map((h) => `${String(h.hour).padStart(2, '0')}时`),
        axisLabel: { color: axisColor, interval: 2, fontSize: 11 },
        axisLine: { show: false },
        axisTick: { show: false },
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        axisLabel: { color: axisColor },
        splitLine: { lineStyle: { color: splitColor } },
      },
      series: [
        {
          name: '创作条数',
          type: 'bar',
          barMaxWidth: 14,
          data: props.hourlyRhythm.map((h) => ({
            value: h.count,
            itemStyle: {
              color:
                h.hour === 23 || h.hour <= 4
                  ? chroma(primary).darken(0.5).hex()
                  : chroma(primary).alpha(0.75).hex(),
              borderRadius: [3, 3, 0, 0],
            },
          })),
        },
      ],
    },
    true,
  )
}

function handleResize() {
  monthlyChart?.resize()
  hourlyChart?.resize()
}

watch(
  [() => props.monthly, () => props.hourlyRhythm, monthlyTab, isDark, themeColor],
  async () => {
    await nextTick()
    renderMonthly()
    renderHourly()
  },
  { deep: true },
)

onMounted(async () => {
  await nextTick()
  renderMonthly()
  renderHourly()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  monthlyChart?.dispose()
  hourlyChart?.dispose()
  monthlyChart = null
  hourlyChart = null
})
</script>

<template>
  <section class="grid grid-cols-1 gap-4 xl:grid-cols-12">
    <div class="xl:col-span-7">
      <ChartPanel
        title="月度趋势"
        :height="320"
        :tabs="monthlyTabs"
        :active-tab="monthlyTab"
        @update:active-tab="(v) => (monthlyTab = v as 'creation' | 'traffic')"
      >
        <div
          ref="monthlyEl"
          class="h-full w-full"
        />
      </ChartPanel>
    </div>

    <div class="xl:col-span-5">
      <ChartPanel
        title="24 小时写作节律"
        :height="320"
      >
        <template #header-extra>
          <span
            v-if="peakPublishHour >= 0"
            class="text-xs text-neutral-400"
          >
            峰值 {{ String(peakPublishHour).padStart(2, '0') }}:00 · 深夜 {{ lateNightPosts }} 次
          </span>
        </template>
        <div
          ref="hourlyEl"
          class="h-full w-full"
        />
      </ChartPanel>
    </div>
  </section>
</template>
