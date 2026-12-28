import { NFormItem, NInput, NInputNumber, NSelect, NSwitch, NTag } from 'naive-ui'
import { defineComponent, type PropType, type VNodeChild } from 'vue'

import ImageInput from '@/components/image-picker/ImageInput.vue'

import type { SysConfigItem } from '@/services/sysconfig'

export interface ConfigItemCustomRendererContext {
  item: SysConfigItem
  value: unknown
  update: (value: unknown) => void
}

export type ConfigItemCustomRenderer = (ctx: ConfigItemCustomRendererContext) => VNodeChild

export default defineComponent({
  name: 'ConfigItem',
  props: {
    item: { type: Object as PropType<SysConfigItem>, required: true },
    valueMap: { type: Object as PropType<Record<string, any>>, required: true },
    jsonBufferMap: { type: Object as PropType<Record<string, string>>, required: true },
    visible: { type: Function as PropType<(i: SysConfigItem) => boolean>, required: true },
    customRenderers: {
      type: Object as PropType<Record<string, ConfigItemCustomRenderer>>,
      default: undefined,
    },
  },
  setup(props) {
    return () => {
      const { item, valueMap, jsonBufferMap, visible, customRenderers } = props

      // 1. 可见性检查
      if (!visible(item)) return null

      // 2. 渲染 Label (Slot 内容)
      const renderLabel = () => (
        <div class='flex items-center gap-2'>
          <span>{item.label || item.key}</span>
          {item.isSensitive && (
            <NTag
              size='small'
              type='error'
              bordered={false}
              class='origin-left scale-90'
            >
              敏感
            </NTag>
          )}
          <NTag
            size='small'
            type='default'
            bordered={false}
            class='scale-90 opacity-50'
          >
            {item.valueType}
          </NTag>
        </div>
      )

      // 3. 渲染控件
      let control: VNodeChild = null
      const customRenderer = customRenderers?.[item.key]
      if (customRenderer) {
        control = customRenderer({
          item,
          value: valueMap[item.key],
          update: (nextValue: unknown) => {
            valueMap[item.key] = nextValue
          },
        })
      } else {
        switch (item.valueType) {
          case 'bool':
            control = <NSwitch v-model:value={valueMap[item.key]} />
            break
          case 'number':
            control = (
              <NInputNumber
                v-model:value={valueMap[item.key]}
                showButton={false}
                clearable
                placeholder='请输入数字'
              />
            )
            break
          case 'enum': {
            const options =
              item.enumOptions?.map((opt) =>
                typeof opt === 'string' ? { label: opt, value: opt } : opt,
              ) || []
            control = (
              <NSelect
                v-model:value={valueMap[item.key]}
                options={options}
                clearable
              />
            )
            break
          }
          case 'json':
            control = (
              <NInput
                v-model:value={jsonBufferMap[item.key]}
                type='textarea'
                autosize={{ minRows: 2, maxRows: 6 }}
                placeholder='请输入 JSON'
                style={{ fontFamily: 'monospace' }}
              />
            )
            break
          case 'string':
          default: {
            const metaInputType = (item.meta as any)?.inputType
            if (metaInputType === 'image') {
              control = (
                <ImageInput
                  value={valueMap[item.key] || null}
                  onUpdate:value={(v: string | null) => {
                    valueMap[item.key] = v ?? ''
                  }}
                />
              )
            } else if (metaInputType === 'textarea') {
              control = (
                <NInput
                  v-model:value={valueMap[item.key]}
                  type='textarea'
                  autosize={{ minRows: 2, maxRows: 10 }}
                  placeholder={item.isSensitive ? '********** (留空不更新)' : ''}
                />
              )
            } else {
              const inputType = metaInputType === 'password' ? 'password' : 'text'
              control = (
                <NInput
                  v-model:value={valueMap[item.key]}
                  type={inputType}
                  clearable
                  showPasswordOn='click'
                  placeholder={item.isSensitive ? '********** (留空不更新)' : ''}
                />
              )
            }
            break
          }
        }
      }

      // 4. 组装 FormItem (使用 Slots)
      return (
        <NFormItem>
          {{
            label: renderLabel, // 这里的函数会被 Vue 渲染为 slot
            default: () => (
              <div class='w-full'>
                {control}
                {/* 5. 渲染描述文字 */}
                {item.description && (
                  <div class='mt-1.5 text-xs leading-relaxed text-gray-400'>{item.description}</div>
                )}
              </div>
            ),
          }}
        </NFormItem>
      )
    }
  },
})
