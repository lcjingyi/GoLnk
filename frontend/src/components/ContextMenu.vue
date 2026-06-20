<script setup>
import { ref, onMounted, onUnmounted, nextTick } from 'vue'

const props = defineProps({
  items: { type: Array, required: true }, // { label, icon?, action?: string, divider?: boolean, disabled?: boolean }
  x: { type: Number, required: true },
  y: { type: Number, required: true }
})

const emit = defineEmits(['close', 'action'])

const menuRef = ref(null)

function handleClick(e) {
  if (menuRef.value && !menuRef.value.contains(e.target)) {
    emit('close')
  }
}

function handleKeydown(e) {
  if (e.key === 'Escape') emit('close')
}

onMounted(() => {
  nextTick(() => {
    // 确保菜单不超出屏幕
    const el = menuRef.value
    if (el) {
      const rect = el.getBoundingClientRect()
      const maxX = window.innerWidth - rect.width - 8
      const maxY = window.innerHeight - rect.height - 8
      if (rect.left > maxX) el.style.left = maxX + 'px'
      if (rect.top > maxY) el.style.top = maxY + 'px'
    }
  })
  document.addEventListener('click', handleClick)
  document.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClick)
  document.removeEventListener('keydown', handleKeydown)
})

function onItemClick(item) {
  if (item.disabled || item.divider) return
  emit('action', item.action || item.label)
  emit('close')
}
</script>

<template>
  <div
    ref="menuRef"
    class="ctx-menu"
    :style="{ left: x + 'px', top: y + 'px' }"
  >
    <template v-for="(item, i) in items" :key="i">
      <div v-if="item.divider" class="ctx-divider"></div>
      <div
        v-else
        class="ctx-item"
        :class="{ disabled: item.disabled }"
        @click.stop="onItemClick(item)"
      >
        <span v-if="item.icon" class="ctx-icon">{{ item.icon }}</span>
        <span class="ctx-label">{{ item.label }}</span>
      </div>
    </template>
  </div>
</template>

<style scoped>
.ctx-menu {
  position: fixed;
  z-index: 9999;
  min-width: 180px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  box-shadow: 0 8px 32px rgba(0,0,0,0.4);
  padding: 6px;
  backdrop-filter: blur(12px);
}
.ctx-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 12px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  color: var(--text-primary);
  font-size: 13px;
  transition: background 0.15s;
}
.ctx-item:hover { background: rgba(74,158,255,0.15); }
.ctx-item.disabled { opacity: 0.35; cursor: not-allowed; }
.ctx-item.disabled:hover { background: transparent; }
.ctx-icon { width: 20px; text-align: center; font-size: 15px; }
.ctx-label { flex: 1; }
.ctx-divider { height: 1px; background: var(--border-color); margin: 4px 8px; }
</style>
