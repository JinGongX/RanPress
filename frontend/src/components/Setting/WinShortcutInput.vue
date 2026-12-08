<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue';

const props = defineProps<{ modelValue: string }>();
const emit = defineEmits(['update:modelValue']);

const modifierKeys = ['Shift', 'Control', 'Alt', 'Meta'] as const;

const modifierLabels: Record<string, string> = {
  Shift: 'Shift',
  Control: 'Ctrl',
  Alt: 'Alt',
  Meta: 'Win', // Windows键
};

const normalizeModifier = (key: string): string => {
  switch (key.toUpperCase()) {
    case 'CMD':
    case 'COMMAND':
    case 'WIN':
    case 'WINDOWS':
      return 'Meta';
    case 'CTRL':
      return 'Control';
    case 'OPTION':
      return 'Alt';
    default:
      return key;
  }
};

const pressedModifiers = ref<Set<string>>(new Set());
const finalModifiers = ref<Set<string>>(new Set());
const mainKey = ref<string | null>(null);

const isRecording = ref(false);
const isFinalized = ref(false);

// 用结构化数据表达按键，模板里直接渲染胶囊状按键标签，不再用 v-html 拼接内联样式字符串
const displayParts = computed(() => {
  const activeSet = isFinalized.value ? finalModifiers.value : pressedModifiers.value;

  const parts: { text: string; active: boolean }[] = modifierKeys.map(key => ({
    text: modifierLabels[key],
    active: activeSet.has(key),
  }));

  if (mainKey.value) {
    parts.push({ text: mainKey.value.toUpperCase(), active: isFinalized.value });
  }

  return parts;
});

const shortcutString = computed(() => {
  if (!isFinalized.value || !mainKey.value || finalModifiers.value.size === 0) {
    return '';
  }
  return [...finalModifiers.value].join('+') + '+' + mainKey.value.toUpperCase();
});

watch(shortcutString, (val) => {
  emit('update:modelValue', val);
});

const startRecording = () => {
  isRecording.value = true;
  isFinalized.value = false;
  mainKey.value = null;
  pressedModifiers.value.clear();
  finalModifiers.value.clear();
};

const stopRecording = () => {
  isRecording.value = false;
};

const finalize = () => {
  if (pressedModifiers.value.size === 0 || !mainKey.value) {
    startRecording();
    return;
  }
  isFinalized.value = true;
  finalModifiers.value = new Set(pressedModifiers.value);
};

const clearAll = () => {
  isRecording.value = false;
  isFinalized.value = false;
  pressedModifiers.value.clear();
  finalModifiers.value.clear();
  mainKey.value = null;
  emit('update:modelValue', '');
};

const onKeyDown = (e: KeyboardEvent) => {
  if (!isRecording.value || isFinalized.value) return;

  if (modifierKeys.includes(e.key as any)) {
    pressedModifiers.value.add(e.key);
  } else if (!['Tab', 'Escape'].includes(e.key)) {
    mainKey.value = e.key.length === 1 ? e.key.toUpperCase() : e.key;
    finalize();

    // 主键按下后立即取消焦点（触发 blur 逻辑）
    (document.activeElement as HTMLElement)?.blur();
  }
  e.preventDefault();
};

const onKeyUp = (e: KeyboardEvent) => {
  if (!isRecording.value || isFinalized.value) return;
  if (modifierKeys.includes(e.key as any)) {
    pressedModifiers.value.delete(e.key);
  }
};

onMounted(() => {
  window.addEventListener('keydown', onKeyDown);
  window.addEventListener('keyup', onKeyUp);
});

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeyDown);
  window.removeEventListener('keyup', onKeyUp);
});

// 初始化值支持：从 modelValue 拆解 modifier 和主键
watch(() => props.modelValue, (val) => {
  if (!val) {
    clearAll();
    return;
  }

  const parts = val.split('+').map(normalizeModifier);
  const mods = parts.filter(p => modifierKeys.includes(p as any));
  const key = parts.find(p => !modifierKeys.includes(p as any));

  if (mods.length && key) {
    finalModifiers.value = new Set(mods);
    mainKey.value = key;
    isFinalized.value = true;
  } else {
    clearAll(); // 防止非法值
  }
}, { immediate: true });
</script>

<template>
  <!-- 自定义可聚焦容器：摆脱 a-input 的默认输入框视觉，和 ShortcutInput.vue（mac 版）保持统一样式 -->
  <div
    tabindex="0"
    role="button"
    @focus="startRecording"
    @mousedown.stop
    @blur="stopRecording"
    :class="[
      'inline-flex items-center gap-1.5 h-8 min-w-[136px] px-2.5 rounded-md text-xs font-mono cursor-pointer transition-colors outline-none',
      isRecording
        ? 'bg-indigo-50 ring-2 ring-indigo-500 dark:bg-indigo-500/10'
        : 'bg-gray-100 hover:bg-gray-200 dark:bg-gray-800 dark:hover:bg-gray-700'
    ]"
  >
    <template v-if="displayParts.length">
      <span
        v-for="(part, idx) in displayParts"
        :key="idx"
        :class="[
          'font-semibold',
          part.active ? 'text-indigo-600 dark:text-indigo-400' : 'text-gray-400 dark:text-gray-500'
        ]"
      >{{ part.text }}</span>
    </template>
    <span v-else class="text-gray-400 dark:text-gray-500">—</span>

    <button
      v-if="isFinalized"
      type="button"
      title="清除"
      @click.stop="clearAll"
      class="ml-auto w-4 h-4 flex items-center justify-center rounded-full text-gray-400 hover:text-gray-700 hover:bg-gray-200 dark:hover:text-gray-200 dark:hover:bg-gray-700 transition-colors"
    >✕</button>
  </div>
</template>
