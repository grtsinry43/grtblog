import { useMessage } from 'naive-ui'
import { reactive, ref, computed, onMounted, toRef } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { useLeaveConfirm } from '@/composables'
import { useImageExtInfo } from '@/composables/use-image-ext-info'
import { clonePresentation, normalizePresentation } from '@/features/extensions/model/presentation'
import { createArticle, getArticle, updateArticle } from '@/services/articles'

import type { ContentExtInfo } from '@/types/ext-info'
import type { ContentPresentation } from '@shared/extensions'

export interface ArticleEditorForm {
  title: string
  summary: string
  aiSummary: string | null
  leadIn: string
  content: string
  cover: string
  categoryId: number | null
  tagIds: number[]
  shortUrl: string
  isPublished: boolean
  isTop: boolean
  isOriginal: boolean
  allowComment: boolean
  presentation: ContentPresentation | null
}

export function useArticleForm() {
  const route = useRoute()
  const router = useRouter()
  const message = useMessage()

  // ID 解析：处理 'new' 或具体的数字 ID
  const articleId = computed(() => {
    const param = route.params.id
    if (!param || param === 'new') return null
    const id = Number(param)
    return Number.isFinite(id) ? id : null
  })

  const isCreating = computed(() => articleId.value === null)
  const loading = ref(false)
  const saving = ref(false)
  const initialSnapshot = ref('')

  // 表单数据模型
  const form = reactive<ArticleEditorForm>({
    title: '',
    summary: '',
    aiSummary: null as string | null,
    leadIn: '',
    content: '',
    cover: '',
    categoryId: null as number | null,
    tagIds: [] as number[],
    shortUrl: '',
    isPublished: false,
    isTop: false,
    isOriginal: true,
    allowComment: true,
    presentation: null,
  })

  const baseExtInfo = ref<ContentExtInfo | null>(null)
  const { extInfo, processing } = useImageExtInfo({
    content: toRef(form, 'content'),
    baseExtInfo,
  })

  // 脏检查逻辑
  const takeSnapshot = () => JSON.stringify(form)
  const isDirty = computed(
    () => initialSnapshot.value !== '' && takeSnapshot() !== initialSnapshot.value,
  )

  // 获取数据
  async function fetch() {
    if (isCreating.value) {
      initialSnapshot.value = takeSnapshot()
      return null
    }

    loading.value = true
    try {
      const data = await getArticle(articleId.value!)

      // 数据回填
      form.title = data.title
      form.summary = data.summary || ''
      form.aiSummary = data.aiSummary ?? null
      form.leadIn = data.leadIn || ''
      form.content = data.content
      form.cover = data.cover || ''
      form.categoryId = data.categoryId ?? null
      // 注意：这里只负责回填 ID，Tags 的名字显示交给 useTaxonomySelect 处理
      form.tagIds = data.tags?.map((t) => t.id) ?? []
      form.shortUrl = data.shortUrl
      form.isPublished = data.isPublished
      form.isTop = data.isTop
      form.isOriginal = data.isOriginal
      form.allowComment = data.allowComment
      form.presentation = data.presentation ? clonePresentation(data.presentation) : null
      baseExtInfo.value = data.extInfo ?? null

      initialSnapshot.value = takeSnapshot()
      return data // 返回完整数据供外部使用（如初始化标签名）
    } catch (e) {
      console.error(e)
      message.error('无法加载文章数据')
      router.replace({ name: 'articleList' })
      return null
    } finally {
      loading.value = false
    }
  }

  // 保存数据
  async function save() {
    if (!form.title.trim()) return message.error('请输入标题')
    if (!form.content.trim()) return message.error('请输入正文内容')
    if (!isCreating.value && !form.shortUrl.trim()) return message.error('短链接不能为空')

    saving.value = true
    try {
      // 构造 payload，去除空字符串
      const normalizedPresentation = normalizePresentation(form.presentation)
      const payload = {
        ...form,
        aiSummary: form.aiSummary || null,
        leadIn: form.leadIn || null,
        cover: form.cover || null,
        shortUrl: form.shortUrl,
        extInfo: extInfo.value ?? undefined,
        presentation: isCreating.value
          ? (normalizedPresentation ?? undefined)
          : (normalizedPresentation ?? {}),
      }

      if (isCreating.value) {
        await createArticle(payload)
        message.success('创建成功')
      } else {
        await updateArticle(articleId.value!, payload)
        message.success('更新成功')
      }

      // 保存成功后更新快照，避免触发离开提示
      initialSnapshot.value = takeSnapshot()

      // 保存后跳转回列表 (保持原逻辑)
      router.push({ name: 'articleList' })
    } catch (e: any) {
      message.error(e.message || '保存失败')
    } finally {
      saving.value = false
    }
  }

  // 注册离开确认
  useLeaveConfirm({
    when: isDirty,
    title: '未保存的更改',
    content: '当前内容未保存，确定要离开吗？',
    positiveText: '离开',
    negativeText: '继续编辑',
  })

  // 挂载时自动获取
  onMounted(fetch) // 注意：这里 fetch 的返回值在 onMounted 里无法被 setup 直接拿到，所以我们在 edit.vue 里还要再显式调用一次或者由 edit.vue 接管 onMounted

  return {
    form,
    loading,
    saving,
    imageProcessing: processing,
    extInfo,
    baseExtInfo,
    isCreating,
    isDirty,
    fetch,
    save,
  }
}
