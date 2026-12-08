<script setup lang="ts">
import { ref,watch ,onMounted,nextTick} from 'vue'
import ListItem from '../Setting/ListRow.vue'
import ShortcutInput from '../Setting/ShortcutInput.vue';
import WinShortcutInput from '../Setting/WinShortcutInput.vue';
import { parseShortcutToHotkeyWin,parseShortcutToHotkey,formatHotkeyStringmac ,formatHotkeyStringWin} from '../../utils/hotkeyUtils.js'; // 🔁 引入工具函数

import { UpHotkey,GetHotkeys} from '../../../bindings/changeme/internal/services/hotkeyservice.js';
import { IsmacOS } from '../../utils/osinfo.js'
import { message } from 'ant-design-vue';
const ismacos=ref(false)
// const modelValue = ref(false)
const OpenShortcut = ref('');
const OpenSetting = ref('');

const isInitialized = ref(false);

let lastSaved = '';
//const action = 'OpenSearch';
// 监听变化自动保存
// watch(OpenShortcut, async (newShortcut) => {
//   if (!isInitialized.value) return;

//   if (!newShortcut || newShortcut === lastSaved) return;

//   try {
//     if(ismacos.value){
//       await SendHanld(1,newShortcut);
//     }else{
//       await SendHanldWin(1,newShortcut);
//     }
//   } catch (e: any) {
//     message.success('快捷键保存失败: ' + e.message);
//   }
// },{ flush: 'post' }
// );


watch(OpenSetting, async (newShortcut) => {
  if (!isInitialized.value) return;

  if (!newShortcut || newShortcut === lastSaved) return;
  try {
    if(ismacos.value){
      await SendHanld(1,newShortcut);
    }else{
      await SendHanldWin(1,newShortcut);
    }
  } catch (e: any) {
    message.success('快捷键保存失败: ' + e.message);
  }
},{ flush: 'post' }
);


const SendHanld = async (item,newShortcut) => {
  try {
    const parsed = parseShortcutToHotkey(newShortcut);
    if (!parsed) {
      console.error('❌ 快捷键格式错误:', newShortcut);
      return;
    }
    message.success('快捷键已保存');
    await UpHotkey(item,parsed.key, parsed.modifier);
  } catch (e: any) {
    message.success('快捷键保存失败: ' + e.message);
  }
};

const SendHanldWin = async (item,newShortcut) => {
  try {
    const parsed = parseShortcutToHotkeyWin(newShortcut);
    if (!parsed) {
      console.error('❌ 快捷键格式错误:', newShortcut);
      return;
    }
    message.success('快捷键已保存');
    await UpHotkey(item,parsed.key, parsed.modifier);
  } catch (e: any) {
    message.success('快捷键保存失败: ' + e.message);
  }
};

interface HotkeyItem {
  id: number;
  keycode: number;
  modifiers: number;
}
const hotkeyentry = ref<HotkeyItem[]>([]);

const Gethotkey = async () => {
  hotkeyentry.value = (await GetHotkeys()) ?? [];
  if (hotkeyentry.value && hotkeyentry.value.length > 0) {
    if(ismacos.value){
      //OpenShortcut.value = formatHotkeyStringmac(hotkeyentry.value[0].keycode, hotkeyentry.value[0].modifiers);
      OpenSetting.value = formatHotkeyStringmac(hotkeyentry.value[0].keycode, hotkeyentry.value[0].modifiers);
    }
    else{
      //OpenShortcut.value = formatHotkeyStringWin(hotkeyentry.value[0].keycode, hotkeyentry.value[0].modifiers);
      OpenSetting.value = formatHotkeyStringWin(hotkeyentry.value[0].keycode, hotkeyentry.value[0].modifiers);
    }
    await nextTick();
    isInitialized.value = true;
  }
};


onMounted(async() => {
  ismacos.value=IsmacOS()
  Gethotkey();
  // 等下一轮 DOM 渲染完成后才启用监听，避免初始赋值触发 watch
});

</script>

<template>
  <h2 class="text-lg font-semibold text-slate-800 dark:text-slate-100 mb-4">{{ $t('components.general.title.shortcut') }}</h2>
  <div>
    <!-- 外层容器统一为弹窗内其它分类使用的边框风格（border + slate 色系 + rounded-xl），不再用 bg-white/shadow -->
    <div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden divide-y divide-slate-100 dark:divide-slate-800">
      <!-- <ListItem :label="$t('components.general.label.open_second')" :subLabel="$t('components.general.subLabel.ht_shortcut')">
        <ShortcutInput v-if="ismacos" v-model:modelValue="OpenShortcut" />
        <WinShortcutInput v-else v-model:modelValue="OpenShortcut" />
      </ListItem> -->
      <ListItem :label="$t('components.general.label.open_setting')" subLabel="">
        <ShortcutInput v-if="ismacos" v-model:modelValue="OpenSetting" />
        <WinShortcutInput v-else v-model:modelValue="OpenSetting" />
      </ListItem>
    </div>
  </div>
</template>
