<script setup>
import { ref } from 'vue'
import ShortcutCard from './ShortcutCard.vue'
import ContextMenu from './ContextMenu.vue'

defineProps({
  shortcuts: { type: Array, default: () => [] }
})

const emit = defineEmits(['categoryChanged', 'delete', 'newShortcut', 'newCategory', 'refresh'])

const ctxMenu = ref(null)

const ctxItems = [
  { label: '新建快捷方式', icon: '➕', action: 'newShortcut' },
  { label: '新建分类', icon: '🏷️', action: 'newCategory' },
  { label: '', divider: true },
  { label: '刷新', icon: '⟳', action: 'refresh' },
]

function onGridContextMenu(e) {
  // 只在点击空白区域时触发（不是卡片）
  if (e.target.closest('.shortcut-card')) return
  e.preventDefault()
  ctxMenu.value = { x: e.clientX, y: e.clientY }
}

function onCtxAction(action) {
  emit(action)
}
</script>

<template>
  <div class="shortcut-grid-container" @contextmenu="onGridContextMenu">
    <div v-if="shortcuts.length === 0" class="grid-empty">
      <div class="empty-icon">📭</div>
      <div>暂无快捷方式</div>
      <div style="font-size: 13px; color: var(--text-muted); margin-top: 8px;">
        右键点击添加，或拖拽快捷方式到下方区域
      </div>
    </div>
    <div v-else class="shortcut-grid">
      <ShortcutCard
        v-for="s in shortcuts"
        :key="s.id"
        :shortcut="s"
        @category-changed="emit('categoryChanged')"
        @delete="(id) => emit('delete', id)"
      />
    </div>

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
