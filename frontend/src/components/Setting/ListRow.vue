<script setup lang="ts">
defineProps<{
  label: string
  subLabel?: string
}>()
</script>

<template>
  <div class="flex items-center justify-between gap-4 px-4 py-3.5">
    <!-- 左侧文字说明区：标题 + 副标题 -->
    <div class="text-left min-w-0 flex-1">
      <div class="text-sm text-gray-900 font-medium dark:text-white leading-snug">{{ label }}</div>
      <div v-if="subLabel" class="text-xs text-gray-400 dark:text-gray-500 mt-0.5 leading-snug">{{ subLabel }}</div>
    </div>

    <!-- 右侧控件区：不再用 <label> 包裹，避免多控件场景下的语义/样式问题 -->
    <div class="flex items-center justify-end shrink-0">
      <slot />
    </div>
  </div>
</template>
