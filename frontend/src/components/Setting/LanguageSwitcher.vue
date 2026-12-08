<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { i18n, setupI18n } from '../../utils/i18n'
import { Locale } from '../../locales'
import { SetLanguage } from '../../../bindings/changeme/internal/services/appservice'

const locale = computed({
  get: () => i18n.global.locale.value,
  set: (val) => {
    switchLang(val as Locale)
  }
})

const switchLang = async (lang: Locale) => {
  await setupI18n(lang) // 切换语言并更新 i18n 实例
  await SetLanguage(lang) // 更新配置项中的语言设置 and 更新菜单语言
}

const languageOptions: { value: Locale; label: string }[] = [
  { value: 'zh', label: '简体中文' },
  { value: 'en', label: 'English' },
  { value: 'zh-HK', label: '繁體中文' }
]
</script>

<template>
  <!-- 按钮式语言选择：彻底摆脱 a-select 的默认视觉，和项目整体 Tailwind 风格统一 -->
  <div class="flex items-center gap-1 p-1 rounded-lg bg-gray-100 dark:bg-gray-800">
    <button
      v-for="opt in languageOptions"
      :key="opt.value"
      type="button"
      @click="locale = opt.value"
      :class="[
        'px-2.5 py-1.5 text-xs font-medium rounded-md transition-colors whitespace-nowrap',
        locale === opt.value
          ? 'bg-white text-gray-900 shadow-xs dark:bg-gray-600 dark:text-white'
          : 'text-gray-500 hover:text-gray-800 dark:text-gray-400 dark:hover:text-gray-100'
      ]"
    >
      {{ opt.label }}
    </button>
  </div>
</template>
