<script setup lang="ts">
import { Compartment, EditorState } from '@codemirror/state'
import { oneDark } from '@codemirror/theme-one-dark'
import { EditorView, placeholder as cmPlaceholder } from '@codemirror/view'
import { basicSetup } from 'codemirror'
import { storeToRefs } from 'pinia'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { usePreferencesStore } from '@/stores/preferences'

const props = defineProps<{
  modelValue: string
  language: 'css' | 'js'
  placeholder?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const containerRef = ref<HTMLDivElement | null>(null)
const { isDark } = storeToRefs(usePreferencesStore())

const themeCompartment = new Compartment()
const langCompartment = new Compartment()
const placeholderCompartment = new Compartment()

let view: EditorView | null = null
let syncingFromProp = false
let disposed = false

const MONO_FONT_FAMILY =
  "'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace"

const baseTheme = EditorView.theme({
  '&': {
    height: '100%',
    fontSize: '13px',
    fontFamily: MONO_FONT_FAMILY,
  },
  '.cm-scroller': {
    overflow: 'auto',
    lineHeight: '1.65',
    fontFamily: MONO_FONT_FAMILY,
  },
  '.cm-content': {
    padding: '10px 0',
    fontFamily: MONO_FONT_FAMILY,
  },
  '.cm-gutters': {
    fontFamily: MONO_FONT_FAMILY,
  },
  '&.cm-focused': {
    outline: 'none',
  },
})

async function loadLanguageExtension(lang: 'css' | 'js') {
  if (lang === 'css') {
    const mod = await import('@codemirror/lang-css')
    return mod.css()
  }
  const mod = await import('@codemirror/lang-javascript')
  return mod.javascript({ typescript: false })
}

onMounted(async () => {
  if (!containerRef.value) return
  const langExt = await loadLanguageExtension(props.language)
  if (disposed || !containerRef.value) return

  const state = EditorState.create({
    doc: props.modelValue,
    extensions: [
      basicSetup,
      baseTheme,
      EditorView.lineWrapping,
      langCompartment.of(langExt),
      themeCompartment.of(isDark.value ? oneDark : []),
      placeholderCompartment.of(props.placeholder ? cmPlaceholder(props.placeholder) : []),
      EditorView.updateListener.of((update) => {
        if (update.docChanged && !syncingFromProp) {
          emit('update:modelValue', update.state.doc.toString())
        }
      }),
    ],
  })

  view = new EditorView({
    state,
    parent: containerRef.value,
  })
})

watch(
  () => props.modelValue,
  (next) => {
    if (!view) return
    const current = view.state.doc.toString()
    if (next === current) return
    syncingFromProp = true
    view.dispatch({
      changes: { from: 0, to: current.length, insert: next },
    })
    syncingFromProp = false
  },
)

watch(isDark, (dark) => {
  if (!view) return
  view.dispatch({
    effects: themeCompartment.reconfigure(dark ? oneDark : []),
  })
})

watch(
  () => props.language,
  async (lang) => {
    const langExt = await loadLanguageExtension(lang)
    if (disposed || !view) return
    view.dispatch({
      effects: langCompartment.reconfigure(langExt),
    })
  },
)

watch(
  () => props.placeholder,
  (text) => {
    if (!view) return
    view.dispatch({
      effects: placeholderCompartment.reconfigure(text ? cmPlaceholder(text) : []),
    })
  },
)

onBeforeUnmount(() => {
  disposed = true
  view?.destroy()
  view = null
})
</script>

<template>
  <div
    ref="containerRef"
    class="presentation-cm-wrap h-full min-h-[260px] w-full overflow-hidden rounded-naive border border-naive-border"
  />
</template>

<style scoped>
.presentation-cm-wrap :deep(.cm-editor) {
  height: 100%;
  font-size: 13px;
  line-height: 1.65;
  letter-spacing: 0;
}

.presentation-cm-wrap :deep(.cm-scroller),
.presentation-cm-wrap :deep(.cm-content),
.presentation-cm-wrap :deep(.cm-line),
.presentation-cm-wrap :deep(.cm-gutters),
.presentation-cm-wrap :deep(.cm-gutterElement) {
  font-family:
    'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono',
    'Courier New', monospace !important;
}

.presentation-cm-wrap :deep(.cm-content) {
  padding: 10px 12px;
}

.presentation-cm-wrap :deep(.cm-gutters),
.presentation-cm-wrap :deep(.cm-gutterElement) {
  opacity: 1;
}
</style>
