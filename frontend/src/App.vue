<script setup>
import { ref, computed, onMounted } from 'vue'
import CategoryPanel from './components/CategoryPanel.vue'
import SearchBar from './components/SearchBar.vue'
import ShortcutGrid from './components/ShortcutGrid.vue'
import DropZone from './components/DropZone.vue'
import CategoryManager from './components/CategoryManager.vue'
import NewShortcutDialog from './components/NewShortcutDialog.vue'

const shortcuts = ref([])
const categories = ref([])
const loading = ref(true)
const searchQuery = ref('')
const activeCategory = ref('all')
const showCatManager = ref(false)
const showNewShortcut = ref(false)
const stats = ref({ total: 0, valid: 0, invalid: 0, cached: 0 })

const filteredShortcuts = computed(() => {
  let list = shortcuts.value
  if (activeCategory.value !== 'all') {
    list = list.filter(s => s.category === activeCategory.value)
  }
  if (searchQuery.value.trim()) {
    const q = searchQuery.value.toLowerCase()
    list = list.filter(s =>
      s.name.toLowerCase().includes(q) ||
      s.targetPath.toLowerCase().includes(q)
    )
  }
  return list
})

async function loadShortcuts() {
  loading.value = true
  try {
    const result = await window.go.main.App.GetShortcuts()
    shortcuts.value = result.shortcuts || []
    categories.value = result.categories || []
    stats.value = {
      total: result.totalCount || 0,
      valid: result.validCount || 0,
      invalid: result.invalidCount || 0,
      cached: result.cachedCount || 0
    }
  } catch (err) {
    console.error('加载失败:', err)
  } finally {
    loading.value = false
  }
}

async function deleteShortcut(id) {
  await window.go.main.App.RemoveShortcut(id)
  await loadShortcuts()
}

onMounted(() => { loadShortcuts() })
</script>

<template>
  <div class="app-layout">
    <CategoryPanel
      :categories="categories"
      :active="activeCategory"
      :totalCount="stats.total"
      @select="activeCategory = $event"
    />

    <div class="main-content">
      <div class="header">
        <SearchBar v-model="searchQuery" />
        <div class="stats-bar">
          <div class="stat-item">
            <span class="stat-dot total"></span>
            {{ stats.total }} 个
          </div>
          <div class="stat-item">
            <span class="stat-dot valid"></span>
            {{ stats.valid }} 有效
          </div>
          <div class="stat-item">
            <span class="stat-dot invalid"></span>
            {{ stats.invalid }} 失效
          </div>
          <div class="stat-item" v-if="stats.cached > 0" style="color: var(--accent-orange);">
            <span class="stat-dot" style="background: var(--accent-orange);"></span>
            {{ stats.cached }} 缓存
          </div>
        </div>
        <button class="refresh-btn" @click="showCatManager = true" title="管理分类">🏷️ 分类</button>
        <button class="refresh-btn" @click="showNewShortcut = true" title="新建快捷方式">➕ 新建</button>
        <button class="refresh-btn" :class="{ loading }" @click="loadShortcuts">
          <span v-if="loading" class="spinner">⟳</span>
          <span v-else>⟳</span>
          刷新
        </button>
      </div>

      <ShortcutGrid
        v-if="!loading"
        :shortcuts="filteredShortcuts"
        @category-changed="loadShortcuts"
        @delete="deleteShortcut"
        @new-shortcut="showNewShortcut = true"
        @new-category="showCatManager = true"
        @refresh="loadShortcuts"
      />
      <div v-else class="loading-container">
        <div class="loading-spinner"></div>
        <div class="loading-text">正在扫描桌面快捷方式...</div>
      </div>

      <DropZone />
    </div>

    <!-- 弹窗 -->
    <CategoryManager
      v-if="showCatManager"
      @close="showCatManager = false"
      @updated="loadShortcuts"
    />
    <NewShortcutDialog
      v-if="showNewShortcut"
      @close="showNewShortcut = false"
      @created="loadShortcuts"
    />
  </div>
</template>
