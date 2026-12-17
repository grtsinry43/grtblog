<script setup lang="ts">
import { NMenu, NScrollbar } from 'naive-ui'
import { storeToRefs } from 'pinia'
import { ref, useTemplateRef, watch } from 'vue'

import router from '@/router'
import { toRefsPreferencesStore, useUserStore } from '@/stores'

import type { MenuInst, MenuProps } from 'naive-ui'

const { sidebarMenu, isDark } = toRefsPreferencesStore()

const { menuList } = storeToRefs(useUserStore())

const menuRef = useTemplateRef<MenuInst>('menuRef')

const menuActiveKey = ref('')

const menuNodeProps: MenuProps['nodeProps'] = (option) => {
  if (option.key === 'annualReport') {
    return {
      class: 'annual-report-menu-item',
    }
  }
  return {}
}

watch(
  () => router.currentRoute.value,
  (newRoute) => {
    menuActiveKey.value = newRoute.name as string
    menuRef.value?.showOption(menuActiveKey.value)
  },
  {
    immediate: true,
  },
)
</script>
<template>
  <NScrollbar>
    <NMenu
      ref="menuRef"
      :class="{ 'sidebar-menu-dark': isDark }"
      :collapsed-width="sidebarMenu.minWidth"
      :collapsed="sidebarMenu.collapsed"
      :collapsed-icon-size="20"
      :value="menuActiveKey"
      :options="menuList"
      :node-props="menuNodeProps"
      :dropdown-props="{
        size: 'medium',
        trigger: 'click',
      }"
    />
  </NScrollbar>
</template>

<style scoped>
:deep(.annual-report-menu-item) {
  margin-top: 2px;
  margin-bottom: 4px;
}

:deep(.annual-report-menu-item .n-menu-item-content) {
  overflow: hidden;
}

:deep(.annual-report-menu-item .n-menu-item-content::before) {
  background: linear-gradient(
    105deg,
    color-mix(in srgb, var(--primary-color) 14%, transparent) 0%,
    color-mix(in srgb, var(--primary-color) 6%, transparent) 100%
  );
  border: none;
  box-shadow: none;
  transition: background 0.25s ease;
}

:deep(.annual-report-menu-item .n-menu-item-content::after) {
  content: '';
  position: absolute;
  inset: 0 8px;
  border-radius: var(--border-radius);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='120' height='120'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.88' numOctaves='3' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='120' height='120' filter='url(%23n)' opacity='1'/%3E%3C/svg%3E");
  background-size: 120px 120px;
  opacity: 0.08;
  mix-blend-mode: multiply;
  pointer-events: none;
}

:deep(.annual-report-menu-item .n-menu-item-content:hover::before) {
  background: linear-gradient(
    105deg,
    color-mix(in srgb, var(--primary-color) 19%, transparent) 0%,
    color-mix(in srgb, var(--primary-color) 9%, transparent) 100%
  );
}

:deep(.annual-report-menu-item .n-menu-item-content--selected::before) {
  background: linear-gradient(
    105deg,
    color-mix(in srgb, var(--primary-color) 22%, transparent) 0%,
    color-mix(in srgb, var(--primary-color) 11%, transparent) 100%
  );
}

:deep(.annual-report-menu-item .n-menu-item-content__icon) {
  color: var(--primary-color);
  transition: transform 0.25s ease;
}

:deep(.annual-report-menu-item .n-menu-item-content:hover .n-menu-item-content__icon) {
  transform: scale(1.08);
}

:deep(.annual-report-menu-item .n-menu-item-content-header) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 500;
}

:deep(.annual-report-menu-item .n-menu-item-content-header__extra) {
  display: inline-flex;
  align-items: center;
  margin-left: 6px;
}

:deep(.annual-report-new-badge) {
  display: inline-flex;
  align-items: center;
  padding: 2px 6px;
  border-radius: 9999px;
  font-size: 9.5px;
  font-weight: 600;
  line-height: 1.1;
  letter-spacing: 0.06em;
  color: #fff;
  background: var(--primary-color);
  border: none;
}

.sidebar-menu-dark :deep(.annual-report-menu-item .n-menu-item-content::before) {
  background: linear-gradient(
    105deg,
    color-mix(in srgb, var(--primary-color) 22%, transparent) 0%,
    color-mix(in srgb, var(--primary-color) 10%, transparent) 100%
  );
}

.sidebar-menu-dark :deep(.annual-report-menu-item .n-menu-item-content:hover::before) {
  background: linear-gradient(
    105deg,
    color-mix(in srgb, var(--primary-color) 28%, transparent) 0%,
    color-mix(in srgb, var(--primary-color) 14%, transparent) 100%
  );
}

.sidebar-menu-dark :deep(.annual-report-menu-item .n-menu-item-content::after) {
  opacity: 0.1;
  mix-blend-mode: soft-light;
}
</style>
