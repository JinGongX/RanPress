<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { setTheme, getCurrentTheme, ThemeMode } from '../../utils/ThemeManager'

const themevalue = ref<ThemeMode>('light')

const themeOptions: { value: ThemeMode; labelKey: string }[] = [
  { value: 'light', labelKey: 'components.themesetting.select.opt_light' },
  { value: 'dark', labelKey: 'components.themesetting.select.opt_dark' }
]

const themeChange = (val: ThemeMode) => {
  themevalue.value = val
  setTheme(val)
  // 通知子窗口也可以加上 BroadcastChannel
  const bc = new BroadcastChannel('theme')
  bc.postMessage(val)
}

onMounted(() => {
  themevalue.value = getCurrentTheme()
})
</script>

<template>
  <!-- 按钮式主题选择：彻底摆脱 a-select 的默认视觉，和项目整体 Tailwind 风格统一 -->
  <div class="flex items-center gap-1 p-1 rounded-lg bg-gray-100 dark:bg-gray-800">
    <button
      v-for="opt in themeOptions"
      :key="opt.value"
      type="button"
      @click="themeChange(opt.value)"
      :class="[
        'px-3 py-1.5 text-xs font-medium rounded-md transition-colors',
        themevalue === opt.value
          ? 'bg-white text-gray-900 shadow-xs dark:bg-gray-600 dark:text-white'
          : 'text-gray-500 hover:text-gray-800 dark:text-gray-400 dark:hover:text-gray-100'
      ]"
    >
      {{ $t(opt.labelKey) }}
    </button>
  </div>
</template>
