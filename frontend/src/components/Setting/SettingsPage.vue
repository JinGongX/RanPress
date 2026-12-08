<template>
  <!-- 半透明遮罩层：覆盖整个主窗口，仅作视觉遮罩，不响应点击关闭 -->
  <div class="absolute inset-0 z-50 flex items-center justify-center bg-black/30 backdrop-blur-[2px] no-drag">
    <!-- 固定尺寸弹窗卡片：不随主窗口拉伸，macOS 偏好设置风格 -->
    <div
      class="w-[720px] h-[520px] flex overflow-hidden rounded-2xl shadow-2xl ring-1 ring-black/5 font-sans text-slate-900 bg-white dark:bg-gray-950 dark:text-slate-100 select-none"
      @mousedown.stop
    >
      <!-- 左侧分类列表 -->
      <aside class="w-56 shrink-0 flex flex-col border-r border-slate-200/80 bg-[#FBFBFC] dark:bg-gray-900 dark:border-slate-800">
        <!-- 标题 -->
        <div class="pt-5 px-4 pb-3 flex items-center gap-2">
          <span class="text-sm font-semibold text-slate-800 dark:text-slate-100">{{ $t('menus.setting') }}</span>
        </div>

        <!-- 分类导航 -->
        <nav class="flex-1 overflow-y-auto px-3 space-y-1 scrollbar-thin">
          <button
            v-for="item in categories"
            :key="item.key"
            @click="activeKey = item.key"
            :class="[
              'w-full flex items-center gap-2.5 px-2.5 py-2 rounded-lg text-[13px] font-medium transition-colors cursor-pointer text-left',
              activeKey === item.key
                ? 'bg-slate-900 text-white dark:bg-indigo-600 dark:text-white shadow-xs'
                : 'text-slate-600 dark:text-slate-300 hover:bg-slate-200/60 dark:hover:bg-slate-800/70 hover:text-slate-900 dark:hover:text-white'
            ]"
          >
            <component :is="item.icon" class="text-sm shrink-0" />
            <span class="truncate">{{ item.label }}</span>
          </button>
        </nav>

        <!-- 底部版本号小字 -->
        <div class="px-4 py-3 text-[11px] text-slate-400 dark:text-slate-500 border-t border-slate-200/70 dark:border-slate-800">
          RanPress · {{ $t('appmenus.version') }} 
        </div>
      </aside>

      <!-- 右侧详情面板 -->
      <div class="flex-1 flex flex-col min-w-0 bg-white dark:bg-gray-950 overflow-hidden relative">
        <!-- 右上角关闭按钮：唯一的关闭入口 -->
        <button
          @click="$emit('close')"
          title="关闭"
          class="absolute top-3.5 right-3.5 w-6 h-6 flex items-center justify-center rounded-full text-slate-400 hover:text-slate-700 hover:bg-slate-100 dark:hover:text-slate-200 dark:hover:bg-slate-800 transition-colors z-10"
        >
          <CloseOutlined class="text-[11px]" />
        </button>

        <div class="flex-1 overflow-y-auto scrollbar-thin px-10 pb-10 pt-8">
          <div class="max-w-xl space-y-6">

            <!-- ============ 通用 ============ -->
            <!--<section v-if="activeKey === 'general'" class="space-y-6">
              <h2 class="text-lg font-semibold text-slate-800 dark:text-slate-100 mb-4">{{ $t('components.general.title.application') }}</h2>

              <div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden divide-y divide-slate-100 dark:divide-slate-800">
                <ListRow :label="$t('components.general.label.startup')" subLabel="">
                  <input type="checkbox" class="sr-only peer" v-model="launchAtLogin" />
                  <div
                    class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-blue-500 rounded-full peer dark:bg-gray-300 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-500 relative"
                  ></div>
                </ListRow>
                 待后续补充：默认保存路径、启动时恢复上次打开的文档
                <ListRow :label="$t('components.general.label.save_path')" subLabel="">
                  <div class="flex items-center gap-2">
                    <span class="text-xs text-slate-500 dark:text-slate-400 truncate max-w-[180px]" :title="defaultSavePath">
                      {{ defaultSavePath || $t('components.general.label.not_set') }}
                    </span>
                    <button
                      @click="chooseSavePath"
                      class="px-3 py-1.5 text-xs font-medium rounded-md border border-slate-300 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
                    >
                      {{ $t('components.general.label.change') }}…
                    </button>
                  </div>
                </ListRow>

                <ListRow :label="$t('components.general.label.restore_last_doc')" subLabel="">
                  <input type="checkbox" class="sr-only peer" v-model="restoreLastDoc" />
                  <div
                    class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-blue-500 rounded-full peer dark:bg-gray-300 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-500 relative"
                  ></div>
                </ListRow>
                
              </div>
            </section>-->

            <!-- ============ 外观（真实 setTheme 切换逻辑，卡片预览样式） ============ -->
            <section v-if="activeKey === 'appearance'" class="space-y-6">
              <h2 class="text-lg font-semibold text-slate-800 dark:text-slate-100 mb-4">{{ $t('components.general.label.theme') }}</h2>

              <div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
                <ListRow :label="$t('components.general.label.theme')" subLabel="">
                  <ThemeSetting />
                </ListRow>
              </div>
            </section>

            <!-- ============ 语言 ============ -->
            <section v-else-if="activeKey === 'language'" class="space-y-6">
              <h2 class="text-lg font-semibold text-slate-800 dark:text-slate-100 mb-4">{{ $t('components.general.label.language') }}</h2>

              <div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
                <ListRow :label="$t('components.general.label.language')" subLabel="">
                  <LanguageSwitcher />
                </ListRow>
              </div>
            </section>

            <!-- ============ 快捷键（直接复用原有 Shortcut 组件，内部已接入后端绑定） ============ -->
            <section v-else-if="activeKey === 'shortcuts'" class="space-y-6">
              <Shortcut />
            </section>

            <!-- ============ 检查更新 ============ -->
            <section v-else-if="activeKey === 'update'" class="space-y-6">
              <h2 class="text-lg font-semibold text-slate-800 dark:text-slate-100 mb-4">{{ $t('components.general.title.update') }}</h2>

              <div class="flex items-center gap-4 p-4 rounded-xl border border-slate-200 dark:border-slate-800">
                <div class="w-12 h-12 rounded-xl bg-slate-900 dark:bg-indigo-600 flex items-center justify-center shrink-0">
                  <img src="/assets/icon.ico" alt="RanPress" class="w-12 h-12" />
                </div>
                <div class="flex-1 min-w-0 text-left">
                  <div class="text-sm font-semibold text-slate-800 dark:text-slate-100">{{ $t('appmenus.version') }} </div>
                  <div class="text-xs text-slate-400 dark:text-slate-500 mt-0.5">
                    <span v-if="updateStatus === 'latest'" class="text-emerald-500 ml-1">· {{ $t('components.setting.update.up_to_date') }}</span>
                    <span v-else-if="updateStatus === 'available'" class="text-amber-500 ml-1">· {{ latestVersion }}</span>
                  </div>
                </div>
                <button
                  @click="checkForUpdates"
                  :disabled="checkingUpdate"
                  class="px-3.5 py-1.5 text-xs font-medium rounded-md bg-slate-900 dark:bg-indigo-600 text-white hover:opacity-90 disabled:opacity-60 transition-opacity shrink-0"
                >
                  {{ checkingUpdate ? '…' : $t('appmenus.update') }}
                </button>
              </div>
              <!-- 待后续补充：自动检查更新、下次启动自动安装
              <div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden divide-y divide-slate-100 dark:divide-slate-800">
                <ListRow :label="$t('components.general.label.automatic_up')" subLabel="">
                  <input type="checkbox" class="sr-only peer" v-model="autoCheckUpdate" />
                  <div
                    class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-blue-500 rounded-full peer dark:bg-gray-300 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-500 relative"
                  ></div>
                </ListRow>
                <ListRow :label="$t('components.general.label.next_up')" subLabel="">
                  <input type="checkbox" class="sr-only peer" v-model="autoInstallNextLaunch" />
                  <div
                    class="w-11 h-6 bg-gray-200 peer-focus:outline-none peer-focus:ring-2 peer-focus:ring-blue-500 rounded-full peer dark:bg-gray-300 peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-500 relative"
                  ></div>
                </ListRow>
              </div>
              -->
            </section>

            <!-- ============ 关于 ============ -->
            <section v-else-if="activeKey === 'about'" class="space-y-6">
              <div class="flex flex-col items-center text-center pt-6 pb-4">
                <div class="w-16 h-16 rounded-2xl bg-slate-900 dark:bg-indigo-600 flex items-center justify-center shadow-sm mb-3">
                  <img src="/assets/icon.ico" alt="RanPress" class="w-16 h-16" />
                </div>
                <div class="text-base font-semibold text-slate-800 dark:text-slate-100">RanPress</div>
                <div class="text-xs text-slate-400 dark:text-slate-500 mt-1">{{  $t('appmenus.version') }}</div>
              </div>

              <div class="rounded-xl border border-slate-200 dark:border-slate-800 overflow-hidden">
                <a
                  v-for="link in aboutLinks"
                  :key="link.label"
                  @click.prevent="openLink(link.href)"
                  class="flex items-center justify-between px-4 py-3 text-sm text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800/60 border-b border-slate-100 dark:border-slate-800/80 last:border-b-0 transition-colors"
                >
                  <span>{{ link.label }}</span>
                  <RightOutlined class="text-[10px] text-slate-400" />
                </a>
              </div>

              <p class="text-center text-[11px] text-slate-400 dark:text-slate-500 pt-2">
                © {{ currentYear }} RanPress. All rights reserved.
              </p>
            </section>

          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import {
  CloseOutlined,
  DesktopOutlined,
  BgColorsOutlined,
  GlobalOutlined,
  KeyOutlined,
  CloudDownloadOutlined,
  InfoCircleOutlined,
  RightOutlined
} from '@ant-design/icons-vue'
import { useI18n } from 'vue-i18n'
// 直接复用项目里已有的设置相关组件（路径按你项目实际结构调整）
import ListRow from '../Setting/ListRow.vue'
import LanguageSwitcher from '../Setting/LanguageSwitcher.vue'
import ThemeSetting from '../Setting/ThemeSetting.vue'
import Shortcut from '../Shortcut/Index.vue'
import { CheckForUpdates } from '../../../bindings/changeme/internal/services/appservice'
import { Browser } from '@wailsio/runtime'

const { t } = useI18n()
defineEmits(['close'])

/** 左侧分类：通用 / 外观 / 语言 / 快捷键 / 检查更新 / 关于（共 6 个，独立展示）'general' |  */
const activeKey = ref<'appearance' | 'language' | 'shortcuts' | 'update' | 'about'>('appearance')

const categories = computed(() => [
  // { key: 'general', label: '通用', icon: DesktopOutlined },
  { key: 'appearance', label: t('components.setting.label.appearance'), icon: BgColorsOutlined },
  { key: 'language', label: t('components.setting.label.language'), icon: GlobalOutlined },
  { key: 'shortcuts', label: t('components.setting.label.shortcut'), icon: KeyOutlined },
  { key: 'update', label: t('components.setting.label.update'), icon: CloudDownloadOutlined },
  { key: 'about', label: t('components.setting.label.about'), icon: InfoCircleOutlined }
] as const)

// 外观切换逻辑（setTheme + 跨窗口广播）现在完全封装在 ThemeSetting.vue 内部，
// 这里只需要引入渲染即可，不用再重复维护一份状态。

// TODO: 登录时启动建议换成你项目里实际的配置读写逻辑（如调用 Wails 后端的 GetConfig/SetConfig），
// 这里先用本地 ref 占位，和原 general.vue 里 `v-model="modelValue"` 的写法对齐，
// 实际接入时应改为从父组件 props 传入 / 或直接调用配置服务。
const launchAtLogin = ref(false)

// 以下为暂未启用的状态（对应模板中注释掉的"默认保存路径""启动恢复文档""自动检查更新""下次启动自动安装"），
// 后续需要时取消注释并恢复这些声明即可：
// const restoreLastDoc = ref(true)
// const defaultSavePath = ref('')
// const autoCheckUpdate = ref(true)
// const autoInstallNextLaunch = ref(false)
// function chooseSavePath() {
//   // TODO: 替换为实际的文件夹选择逻辑（如调用 Wails runtime.OpenDirectoryDialog）
//   console.log('choose save path')
// }
const openLink = (url) => Browser.OpenURL(url)
const aboutLinks = [
  { label: '开源许可', href: 'https://github.com/JinGongX/RanPress/blob/main/LICENSE' },
  { label: '问题反馈', href: 'https://github.com/JinGongX/RanPress/issues' },
  { label: '项目主页', href: 'https://github.com/JinGongX/RanPress' }
]

const appVersion = ref('1.0.0')
const latestVersion = ref('')
const checkingUpdate = ref(false)
const updateStatus = ref<'idle' | 'latest' | 'available'>('idle')
const currentYear = computed(() => new Date().getFullYear())

// function checkForUpdates() {
//   checkingUpdate.value = true
//   updateStatus.value = 'idle'
//   // TODO: 替换为实际的更新检查逻辑（如调用 Wails 后端 / GitHub Releases API）
//   setTimeout(() => {
//     checkingUpdate.value = false
//     updateStatus.value = 'latest'
//   }, 1200)
// }
const checkForUpdates = async () => {
  if (checkingUpdate.value) return
  checkingUpdate.value = true
  try {
    await CheckForUpdates()
  } catch (error) {
    console.error('检查更新失败:', error)
    //message.error(t('components.update.label.check_failed'))
  } finally {
    checkingUpdate.value = false
  }
}
</script>

<style scoped>
.no-drag {
  -webkit-app-region: no-drag;
  --wails-draggable: no-drag;
}

.scrollbar-thin::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}
.scrollbar-thin::-webkit-scrollbar-thumb {
  background-color: #c1c1c1;
  border-radius: 4px;
}
.dark .scrollbar-thin::-webkit-scrollbar-thumb {
  background-color: #555;
}
.scrollbar-thin::-webkit-scrollbar-track {
  background-color: transparent;
}
</style>
