<script setup>
defineProps({
  categories: { type: Array, default: () => [] },
  active: { type: String, default: 'all' },
  totalCount: { type: Number, default: 0 }
})

const emit = defineEmits(['select'])
</script>

<template>
  <div class="sidebar">
    <div class="sidebar-header">
      <div class="sidebar-logo">
        <div class="logo-icon">🔗</div>
        <span>GoLnk</span>
      </div>
      <div class="sidebar-subtitle">桌面快捷方式管理</div>
    </div>

    <div class="category-list">
      <div
        class="category-item"
        :class="{ active: active === 'all' }"
        @click="emit('select', 'all')"
      >
        <span class="category-icon">📋</span>
        <span class="category-name">全部</span>
        <span class="category-count">{{ totalCount }}</span>
      </div>

      <div
        v-for="cat in categories"
        :key="cat.name"
        class="category-item"
        :class="{ active: active === cat.name }"
        @click="emit('select', cat.name)"
      >
        <span class="category-icon">{{ cat.icon || '📁' }}</span>
        <span class="category-name">{{ cat.name }}</span>
        <span class="category-count">{{ cat.count }}</span>
      </div>
    </div>

    <div style="padding: 16px 20px; border-top: 1px solid var(--border-color); margin-top: auto;">
      <div style="font-size: 12px; color: var(--text-muted);">
        🪟 Windows 桌面
      </div>
    </div>
  </div>
</template>
