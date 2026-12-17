<script setup lang="ts">
import { NAlert, NSkeleton } from 'naive-ui'

import { ScrollContainer } from '@/components'
import AnnualAIConsentModal from '@/features/annual-report/components/AnnualAIConsentModal.vue'
import AnnualAINarrativeSection from '@/features/annual-report/components/AnnualAINarrativeSection.vue'
import AnnualHeaderBar from '@/features/annual-report/components/AnnualHeaderBar.vue'
import AnnualHeroOverview from '@/features/annual-report/components/AnnualHeroOverview.vue'
import AnnualHighlightsGrid from '@/features/annual-report/components/AnnualHighlightsGrid.vue'
import AnnualRhythmCharts from '@/features/annual-report/components/AnnualRhythmCharts.vue'
import { useAnnualReport } from '@/features/annual-report/composables/use-annual-report'

defineOptions({
  name: 'AnnualReport',
})

const {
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
  reload,
  openConsentModal,
  generateAIReport,
  clearAIReport,
  copyMarkdown,
  downloadMarkdown,
} = useAnnualReport()
</script>

<template>
  <ScrollContainer wrapper-class="flex flex-col gap-5 p-4 md:p-6">
    <AnnualHeaderBar
      :years="years"
      :selected-year="selectedYear"
      :loading="loading"
      :has-report="Boolean(report)"
      :has-a-i-report="Boolean(aiReport)"
      :ai-available="aiAvailable"
      :ai-generating="aiGenerating"
      @update:year="selectYear"
      @open-ai-modal="openConsentModal"
      @copy-markdown="copyMarkdown"
      @download-markdown="downloadMarkdown"
      @refresh="reload"
    />

    <NAlert
      v-if="loadError"
      type="error"
      :bordered="false"
    >
      {{ loadError }}
    </NAlert>

    <div
      v-if="loading && !report"
      class="flex flex-col gap-4"
    >
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <NSkeleton
          v-for="i in 4"
          :key="i"
          :height="108"
          :sharp="false"
        />
      </div>
      <NSkeleton
        :height="320"
        :sharp="false"
      />
    </div>

    <template v-else-if="report">
      <AnnualHeroOverview :data="report.data" />

      <AnnualAINarrativeSection
        v-if="aiAvailable"
        :year="report.year"
        :ai-available="aiAvailable"
        :ai-report="aiReport"
        :ai-generating="aiGenerating"
        :ai-stage-message="aiStageMessage"
        :ai-streaming-opening="aiStreamingOpening"
        :ai-error="aiError"
        @open-ai-modal="openConsentModal"
        @clear-ai-report="clearAIReport"
      />

      <AnnualRhythmCharts
        :monthly="report.data.monthly"
        :hourly-rhythm="report.data.hourlyRhythm"
        :peak-publish-hour="report.data.overview.peakPublishHour"
        :late-night-posts="report.data.overview.lateNightPosts"
      />

      <AnnualHighlightsGrid :data="report.data" />
    </template>

    <AnnualAIConsentModal
      v-if="aiAvailable"
      v-model:show="consentModalOpen"
      :year="selectedYear"
      :models="aiModels"
      :initial-preferences="defaultPreferences"
      :generating="aiGenerating"
      @confirm="generateAIReport"
    />
  </ScrollContainer>
</template>
