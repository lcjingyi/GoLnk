<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import ContextMenu from './ContextMenu.vue'

const props = defineProps({
  shortcut: { type: Object, required: true }
})

const emit = defineEmits(['categoryChanged', 'delete', 'openTarget', 'openLocation'])

const launching = ref(false)
const showCategoryPicker = ref(false)
const allCategories = ref([])
const ctxMenu = ref(null) // { x, y }
const iconBase64 = ref('')

const ctxItems = [
  { label: '打开', icon: '▶', action: 'open' },
  { label: '打开文件位置', icon: '📂', action: 'locate' },
  { label: '', divider: true },
  { label: '更改分类', icon: '🏷️', action: 'category' },
  { label: '', divider: true },
  { label: '从工具箱删除', icon: '🗑️', action: 'delete', disabled: false },
]

function getFileIcon(path) {
  if (!path || path === '(无法解析)') return '📄'
  const ext = path.split('.').pop().toLowerCase()
  const icons = {
    exe: '⚡', dll: '📦', doc: '📝', docx: '📝',
    xls: '📊', xlsx: '📊', ppt: '📽', pptx: '📽',
    pdf: '📕', txt: '📄', zip: '📦', rar: '📦',
    '7z': '📦', mp3: '🎵', mp4: '🎬', avi: '🎬',
    mkv: '🎬', jpg: '🖼', png: '🖼', gif: '🖼',
    psd: '🎨', ai: '🎨', html: '🌐', js: '🟨',
    css: '🎨', json: '📋', xml: '📋', dll: '📦'
  }
  return icons[ext] || '📄'
}

async function openTarget() {
  launching.value = true
  try {
    const err = await window.go.main.App.OpenTarget(
      props.shortcut.targetPath,
      props.shortcut.arguments || '',
      props.shortcut.workingDir || ''
    )
    if (err) console.error('打开失败:', err)
  } catch (e) {
    console.error('打开异常:', e)
  } finally {
    launching.value = false
  }
}

function openFileLocation() {
  if (props.shortcut.sourcePath && props.shortcut.sourcePath !== '(无法解析)') {
    window.go.main.App.OpenFileLocation(props.shortcut.sourcePath)
  }
}

function onContextMenu(e) {
  e.preventDefault()
  ctxMenu.value = { x: e.clientX, y: e.clientY }
}

function onCtxAction(action) {
  if (action === 'open') openTarget()
  else if (action === 'locate') openFileLocation()
  else if (action === 'delete') emit('delete', props.shortcut.id)
  else if (action === 'category') showCategoryPicker2()
}

async function showCategoryPicker2() {
  allCategories.value = await window.go.main.App.GetAllCategoryNames()
  showCategoryPicker.value = !showCategoryPicker.value
}

async function setCategory(cat) {
  const catName = cat === '自动' ? '' : cat
  await window.go.main.App.SetShortcutCategory(props.shortcut.id, catName)
  showCategoryPicker.value = false
  emit('categoryChanged')
}

function isCtxActive() { return !!ctxMenu.value }

// 懒加载图标
onMounted(async () => {
	if (props.shortcut.targetPath && props.shortcut.targetPath !== '(无法解析)') {
		try {
			const b64 = await window.go.main.App.GetShortcutIcon(props.shortcut.targetPath)
			if (b64) iconBase64.value = 'data:image/png;base64,' + b64
		} catch (_) {}
	}
})
</script>

<template>
  <div
    class="shortcut-card"
    :class="{ invalid: !shortcut.isValid && !shortcut.isCached }"
    :title="shortcut.targetPath"
    @contextmenu="onContextMenu"
  >
    <div class="card-top">
      <div class="card-icon">
        <img v-if="iconBase64" :src="iconBase64" class="real-icon" />
        <span v-else>{{ getFileIcon(shortcut.targetPath) }}</span>
      </div>
      <div class="card-info">
        <div class="card-name">{{ shortcut.name }}</div>
        <div class="card-target">{{ shortcut.targetPath }}</div>
      </div>
      <!-- 删除按钮（右上角可见） -->
      <button class="delete-btn" @click.stop="emit('delete', shortcut.id)" title="从工具箱删除">✕</button>
    </div>

    <div style="display: flex; align-items: center; gap: 6px; flex-wrap: wrap;">
      <span class="card-badge" :class="shortcut.isValid ? 'badge-valid' : 'badge-invalid'">
        {{ shortcut.isValid ? '✓ 有效' : '✗ 失效' }}
      </span>
      <span v-if="shortcut.isCached" class="card-badge badge-cached">📦 缓存</span>
      <span
        v-if="shortcut.category"
        class="card-badge"
        style="background: var(--bg-glass); color: var(--text-secondary); cursor: pointer;"
        @click.stop="showCategoryPicker2"
        title="点击更改分类"
      >
        {{ shortcut.category }} ▼
      </span>
    </div>

    <!-- 分类下拉 -->
    <div v-if="showCategoryPicker" class="cat-overlay" @click.self="showCategoryPicker = false">
      <div class="cat-dropdown" @click.stop>
        <div
          v-for="cat in allCategories"
          :key="cat"
          class="cat-option"
          :class="{ active: cat === shortcut.category || (cat === '自动' && !shortcut.category) }"
          @click="setCategory(cat)"
        >{{ cat }}</div>
      </div>
    </div>

    <div style="display: flex; gap: 6px; margin-top: 4px;">
      <button class="card-action-btn" :disabled="launching" @click.stop="openTarget">
        {{ launching ? '...' : '▶ 打开' }}
      </button>
      <button
        v-if="shortcut.sourcePath && shortcut.sourcePath !== '(无法解析)'"
        class="card-action-btn secondary" @click.stop="openFileLocation"
      >📂 定位</button>
    </div>

    <!-- 右键菜单 -->
    <ContextMenu
      v-if="ctxMenu"
      :items="ctxItems"
      :x="ctxMenu.x"
      :y="ctxMenu.y"
      @close="ctxMenu = null"
      @action="onCtxAction"
    />
  </div>
</template>

<style scoped>
.card-action-btn {
  flex: 1; padding: 6px 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm); background: var(--bg-glass);
  color: var(--text-secondary); cursor: pointer; font-size: 12px; transition: all 0.2s;
}
.card-action-btn:hover { background: rgba(74,158,255,0.15); color: var(--accent-blue); border-color: var(--accent-blue); }
.card-action-btn.secondary:hover { background: rgba(251,191,36,0.15); color: #fbbf24; border-color: #fbbf24; }
.card-action-btn:disabled { opacity: 0.5; cursor: not-allowed; }

/* 删除按钮（右上角 X） */
.delete-btn {
  position: absolute; top: 8px; right: 8px;
  width: 24px; height: 24px; border: none; border-radius: var(--radius-sm);
  background: transparent; color: var(--text-muted); cursor: pointer;
  display: flex; align-items: center; justify-content: center;
  font-size: 14px; opacity: 0; transition: all 0.2s;
}
.shortcut-card:hover .delete-btn { opacity: 1; }
.delete-btn:hover { background: rgba(248,113,113,0.2); color: var(--accent-red); }
.badge-cached { background: rgba(251,146,60,0.1); color: var(--accent-orange); }

.card-icon img { width: 32px; height: 32px; object-fit: contain; }

/* 分类下拉 */
.cat-overlay { position: fixed; inset: 0; z-index: 500; }
.cat-dropdown {
  position: fixed; z-index: 501;
  min-width: 140px; max-height: 200px; overflow-y: auto;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  box-shadow: var(--shadow-lg);
  /* 放在鼠标点击位置附近 */
  top: 50%; left: 50%; transform: translate(-50%, -50%);
}
.cat-option { padding: 8px 14px; font-size: 13px; cursor: pointer; color: var(--text-secondary); }
.cat-option:hover { background: var(--bg-card-hover); color: var(--text-primary); }
.cat-option.active { color: var(--accent-blue); font-weight: 600; }

.real-icon { width: 32px; height: 32px; object-fit: contain; border-radius: 4px; }
</style>
