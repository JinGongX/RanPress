<script setup lang="ts">
import { toRef } from 'vue'
import {
    Download,
    Settings2,
    Copy,
    FileUp,
    FileDown,
    RotateCcw,
    Check,
    ChevronDown,
    Smartphone,
    Monitor,
    Sparkles,
    PanelRightClose,
    ImagePlus, Save
} from 'lucide-vue-next'
const props = defineProps<{
    docId: string
    docTitle?: string
}>()

const emit = defineEmits<{
    (e: 'content-saved', payload: { docId: string; content: string }): void
}>()
import { useEditorPage } from '../../utils/useEditorPage'
import type { CodeBlockStyle } from '../../utils/exportHtml'
const {
    showSettings,
    tooltipOpen,
    markdownText,
    activeTheme,
    fontSize,
    lineHeight,
    paragraphGap,
    codeStyle,
    mobilePreview,
    editorHost,
    previewHost,
    copied,
    fileInput,
    imageInput,
    theme,
    html,
    articleStyle,
    chooseTheme,
    chooseCodeStyle,
    copyWechat,
    insertLocalImages,
    insertImageInput,
    importFile,
    exportFile,
    resetContent,
    settingsBtnRef,
    toggleSettings,
    themes,
    isSaving,
    isLoading,
    saveSuccessTip,
    hasUnsavedChanges,
    handleSave,
    isEmptyPlaceholderVisible,
    insertSampleContent
} = useEditorPage({
    docId: toRef(props, 'docId'),
    onContentSaved: (payload) => emit('content-saved', payload)
})


</script>

<template>
    <div class="app-shell" :style="{ '--theme-accent': theme.accent }">
        <header class="topbar">
            <div class="top-actions">
                <button class="tool-button" type="button" @click="insertSampleContent">
                    <Sparkles :size="15" />
                    <span>{{ $t('markdown.buttons.example') }}</span>
                </button>
                <!-- <button class="tool-button" @click="fileInput?.click()">
                    <FileUp :size="16" />导入
                </button> 
                <input ref="fileInput" type="file" accept=".md,.markdown,.txt" hidden @change="importFile" />-->
                <button class="tool-button" type="button" @click="insertLocalImages()">
                    <ImagePlus :size="16" />{{ $t('markdown.buttons.image') }}
                </button>
                <input ref="imageInput" type="file" accept="image/*" multiple hidden @change="insertImageInput" />
                <!-- <button class="tool-button" @click="exportFile">
                    <FileDown :size="16" />导出 MD
                </button> -->
                <span class="top-divider"></span>
                <button class="tool-button" @click="resetContent">
                    <RotateCcw :size="15" />{{ $t('markdown.buttons.reset') }}
                </button>
                <button class="primary-button wechat-button" @click="copyWechat">
                    <Check v-if="copied" :size="16" />
                    <Copy v-else :size="16" />{{ copied ? $t('markdown.buttons.copy_success') : $t('markdown.buttons.copy') }}
                </button>
                <button type="button" class="primary-button" :disabled="!docId || isSaving || isLoading"
                    @click="handleSave">
                    <Save :size="16" />
                    <span>
                        <!-- {{ isSaving ? '保存中...' : saveSuccessTip ? '已保存' : hasUnsavedChanges ? '保存*' : '保存' }} -->
                        {{ isSaving
                            ? $t('markdown.buttons.saving')
                            : saveSuccessTip
                            ? $t('markdown.buttons.saved')
                            : hasUnsavedChanges
                            ? $t('markdown.buttons.save_changes')
                            : $t('markdown.buttons.save') }}
                    </span>
                </button>
            </div>
        </header>
        <main class="workspace" :class="{ 'settings-open': showSettings }">
            <section class="editor-panel">
                <div class="panel-heading">
                    <div><span class="panel-kicker">01 / WRITE</span>
                        <h2>{{ $t('markdown.label.editor') }}</h2>
                    </div><span class="live-pill"><i></i> {{ $t('markdown.label.tips.auto_save') }}</span>
                </div>
                <div class="editor-toolbar"><span>{{ $t('markdown.label.article_content') }}</span><span>Markdown</span></div>
                <!-- <div ref="editorHost" class="code-editor scrollbar-thin"></div> -->
                <div class="editor-wrapper relative">
                    <div ref="editorHost" class="editor-editor  scrollbar-thin"></div>
                    <div v-if="!isLoading && isEmptyPlaceholderVisible" class="editor-empty-hint">
                        <p class="hint-title">{{ $t('markdown.label.tips.hint_title') }}</p>
                        <p class="hint-sub">{{ $t('markdown.label.tips.hint_content') }}</p>
                    </div>
                </div>
                <div class="editor-footer"><span>支持标准 Markdown · GFM</span><span>{{ markdownText.length.toLocaleString()
                        }} {{ $t('markdown.label.tips.char_count') }}</span></div>
            </section>
            <section class="preview-panel">
                <div class="preview-top">
                    <div>
                        <span class="panel-kicker">02 / PREVIEW</span>
                        <h2>{{ $t('markdown.label.preview') }}</h2>
                    </div>

                    <div class="preview-actions">
                        <!-- <button class="settings-toggle" :class="{ selected: showSettings }"
                            @click="showSettings = !showSettings">
                            <Settings2 :size="15" /> 
                        </button> -->
                        <div class="preview-switch">
                            <button :class="{ selected: mobilePreview }" @click="mobilePreview = true">
                                <Smartphone :size="15" />{{ $t('markdown.label.tips.mobile') }}
                            </button>
                            <button :class="{ selected: !mobilePreview }" @click="mobilePreview = false">
                                <Monitor :size="15" />{{ $t('markdown.label.tips.desktop') }}
                            </button>
                        </div>
                        <a-tooltip :title="$t('markdown.label.layout_setting')" v-model:open="tooltipOpen" :destroy-tooltip-on-hide="true"
                            @openChange="(val) => (tooltipOpen = val)">
                            <button ref="settingsBtnRef" class="settings-toggle" :class="{ selected: showSettings }"
                                aria-label="{{ $t('markdown.label.layout_setting') }}" @click="toggleSettings">
                                <Settings2 :size="15" />
                            </button>
                        </a-tooltip>
                    </div>
                </div>
                <div class="canvas-area   scrollbar-thin">
                    <div class="phone-frame" :class="{ wide: !mobilePreview }" :style="{ background: theme.bg }">
                        <div class="phone-status"><span>9:11</span><span>●●●</span></div>
                        <div class="wechat-bar"><span>‹</span><span>{{ props.docTitle || '未命名文档'
                        }}</span><span>···</span></div>
                        <article ref="previewHost" class="article-content"
                            :class="[`theme-${theme.id}`, `code-style-${codeStyle}`]" :style="articleStyle"
                            v-html="html"></article>
                        <div class="phone-bottom"><span>{{ $t('markdown.label.tips.phone_bottom_like') }}</span><span>{{ $t('markdown.label.tips.phone_bottom_share') }}</span><span>{{ $t('markdown.label.tips.phone_bottom_collect') }}</span></div>
                    </div>
                </div>
                <div class="preview-caption"><span><i></i> {{ $t('markdown.label.preview') }}</span><span>{{ $t('markdown.label.tips.preview_note') }}</span></div>
            </section>
            <Transition name="settings-drawer">
                <aside class="settings-panel  scrollbar-thin" v-if="showSettings">
                    <div class="settings-heading">
                        <div><span class="panel-kicker">03 / DESIGN</span>
                            <h2>{{ $t('markdown.label.layout_setting') }}</h2>
                        </div>
                        <Sparkles :size="18" class="sparkle" />
                    </div>
                    <div class="setting-section">
                        <div class="section-title"><span>{{ $t('markdown.label.tips.theme_style') }}</span><span class="section-count">{{ themes.length }}
                                STYLES</span></div>
                        <div class="theme-grid"><button v-for="item in themes" :key="item.id" class="theme-card"
                                :class="{ active: activeTheme === item.id }" @click="chooseTheme(item.id)">
                                <div class="theme-swatch" :style="{ background: item.bg, borderColor: item.border }">
                                    <span :style="{ background: item.accent }"></span><i
                                        :style="{ background: item.text, width: '68%' }"></i><i
                                        :style="{ background: item.border, width: '88%' }"></i><i
                                        :style="{ background: item.border, width: '54%' }"></i><b
                                        :style="{ color: item.accent }">Aa</b>
                                </div>
                                <div class="theme-meta"><span>{{ item.name }}</span><small>{{ item.en }}</small></div>
                                <span v-if="activeTheme === item.id" class="selected-dot">
                                    <Check :size="10" />
                                </span>
                            </button></div>
                        <p class="theme-description">{{ theme.description }}</p>
                    </div>
                    <div class="setting-section">
                        <div class="section-title"><span>{{ $t('markdown.label.tips.text_layout') }}</span><span class="section-count">TYPOGRAPHY</span></div>
                        <div class="range-setting">
                            <div><label>{{ $t('markdown.label.tips.font_size') }}</label><strong>{{ fontSize }}px</strong></div>
                            <!-- <input v-model.number="fontSize"
                            type="range" min="14" max="20" step="1" /> -->
                            <a-slider v-model:value="fontSize" :min="14" :max="20" :step="1" />
                        </div>
                        <div class="range-setting">
                            <div><label>{{ $t('markdown.label.tips.line_height') }}</label><strong>{{ lineHeight.toFixed(1) }}</strong></div>
                            <!-- <input v-model.number="lineHeight" type="range" min="1.5" max="2.3" step="0.1" /> -->
                            <a-slider v-model:value="lineHeight" :min="1.5" :max="2.3" :step="0.1" />
                        </div>
                        <div class="range-setting">
                            <div><label>{{ $t('markdown.label.tips.p_height') }}</label><strong>{{ paragraphGap }}px</strong></div>
                            <a-slider v-model:value="paragraphGap" :min="8" :max="32" :step="2" />
                        </div>
                    </div>
                    <div class="setting-section code-style-section">
                        <div class="section-title"><span>{{ $t('markdown.label.tips.code_style') }}</span><span class="section-count">CODE BLOCK</span></div>
                        <div class="code-style-options"><button
                                v-for="item in [{ id: 'macos', name: 'macOS', desc:  $t('markdown.label.tips.code_style_options.0.desc') }, { id: 'github', name: 'GitHub', desc: $t('markdown.label.tips.code_style_options.1.desc') }, { id: 'vscode', name: 'VS Code', desc: $t('markdown.label.tips.code_style_options.2.desc') }]"
                                :key="item.id" :class="{ active: codeStyle === item.id }"
                                @click="chooseCodeStyle(item.id as CodeBlockStyle)"><span class="code-style-preview"
                                    :class="`preview-${item.id}`"><template
                                        v-if="item.id === 'macos'"><i></i><i></i><i></i></template><b
                                        v-else-if="item.id === 'github'">GitHub</b><b v-else>&gt;_</b></span><strong>{{
                                            item.name }}</strong><small>{{
                                        item.desc }}</small></button></div>
                    </div>
                    <div class="settings-tip">
                        <div class="tip-icon">✳</div>
                        <div><strong>{{ $t('markdown.label.tips.settings_tip') }}</strong>
                            <p>{{ $t('markdown.label.tips.settings_tip_content') }}</p>
                        </div>
                    </div>
                    <div class="settings-bottom">
                        <PanelRightClose :size="14" /> {{ $t('markdown.label.tips.local_save') }}
                    </div>
                </aside>
            </Transition>
        </main>
        <footer class="app-footer"><span>RanPress <b>1.0.0</b></span><span>Beautiful WeChat Articles, Powered by
                Markdown.</span><span>CONTENT FIRST · DESIGN BETTER</span></footer>
    </div>
</template>
<style>
/* 全局样式（可放在 main.css 或 tailwind.css） */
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

/* ===== 高度链：从根节点到滚动容器，每一层都要有确定高度 ===== */
html, body, #app {
    height: 100%;
    margin: 0;
    overflow: hidden;
}

/* 整个页面是一个纵向 flex：header / main / footer */
.app-shell, #app > div {          /* 换成你最外层 div 的 class */
    height: 100vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
}

.workspace {
    flex: 1 1 auto;
    min-height: 0;                 /* 关键 */
    overflow: hidden;
}

/* 左右两个面板 */
.editor-panel,
.preview-panel,
.settings-panel {
    display: flex;
    flex-direction: column;
    min-height: 0;                 /* 关键 */
    overflow: hidden;
}

/* 编辑区 */
.editor-wrapper {
    flex: 1 1 auto;
    min-height: 0;                 /* 关键 */
    position: relative;
    overflow: hidden;
}
.editor-editor {
    height: 100%;
    /*overflow: hidden;               交给 CodeMirror 内部滚动 */
}
.editor-editor .cm-editor {
    height: 100%;
}
.editor-editor .cm-scroller {
    overflow: auto !important;
}

/* 预览区 */
.canvas-area {
    flex: 1 1 auto;
    min-height: 0;                 /* 关键 */
    overflow-y: auto;
}

/* 设置抽屉自身滚动 */
.settings-panel {
    overflow-y: auto;
}

/* 滚动区域禁止成为 Wails 拖拽区（Windows 上会吞掉滚轮） */
.editor-panel, .preview-panel, .settings-panel,
.canvas-area, .cm-scroller {
    --wails-draggable: no-drag;
    -webkit-app-region: no-drag;
}

/* Windows 上让 CodeMirror 的滚动条也是细的 */
.cm-scroller::-webkit-scrollbar { width: 6px; height: 6px; }
.cm-scroller::-webkit-scrollbar-thumb { background: #555; border-radius: 4px; }
.cm-scroller::-webkit-scrollbar-track { background: transparent; }
</style>
