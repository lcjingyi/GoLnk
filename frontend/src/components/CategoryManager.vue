<script setup>
import { ref, onMounted } from 'vue'

const emit = defineEmits(['close', 'updated'])

const customCategories = ref([])
const newCategoryName = ref('')
const msg = ref('')
const msgType = ref('') // 'success' | 'error'

async function loadCategories() {
  customCategories.value = await window.go.main.App.GetCustomCategories()
}

async function addCategory() {
  const name = newCategoryName.value.trim()
  if (!name) return
  const err = await window.go.main.App.AddCustomCategory(name)
  if (err) {
    msg.value = err
    msgType.value = 'error'
  } else {
    msg.value = '✅ 已添加'
    msgType.value = 'success'
    newCategoryName.value = ''
    await loadCategories()
    emit('updated')
  }
  setTimeout(() => { msg.value = '' }, 2000)
}

async function removeCategory(name) {
  const err = await window.go.main.App.RemoveCustomCategory(name)
  if (err) {
    msg.value = err
    msgType.value = 'error'
  } else {
    msg.value = '🗑️ 已删除'
    msgType.value = 'success'
    await loadCategories()
    emit('updated')
  }
  setTimeout(() => { msg.value = '' }, 2000)
}

onMounted(loadCategories)
</script>

<template>
  <div class="modal-overlay" @click.self="emit('close')">
    <div class="modal-panel">
      <div class="modal-header">
        <span>⚙️ 管理自定义分类</span>
        <button class="modal-close" @click="emit('close')">✕</button>
      </div>

      <div class="modal-body">
        <!-- 添加分类 -->
        <div style="display: flex; gap: 8px; margin-bottom: 16px;">
          <input
            v-model="newCategoryName"
            class="modal-input"
            placeholder="输入新分类名称..."
            @keyup.enter="addCategory"
          />
          <button class="btn-primary" @click="addCategory">添加</button>
        </div>

        <!-- 消息 -->
        <div v-if="msg" class="msg" :class="msgType">{{ msg }}</div>

        <!-- 自定义分类列表 -->
        <div v-if="customCategories.length === 0" class="empty-hint">
          暂无自定义分类，在上方添加
        </div>
        <div v-else class="cat-list">
          <div v-for="cat in customCategories" :key="cat" class="cat-row">
            <span class="cat-name">{{ cat }}</span>
            <button class="btn-danger" @click="removeCategory(cat)">删除</button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,0.5);
  display: flex; align-items: center; justify-content: center;
}
.modal-panel {
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-lg);
  padding: 0;
  width: 420px;
  max-height: 80vh;
  overflow: hidden;
  box-shadow: var(--shadow-lg);
}
.modal-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border-color);
  font-size: 16px; font-weight: 600;
}
.modal-close {
  background: none; border: none; color: var(--text-muted);
  cursor: pointer; font-size: 18px; padding: 4px;
}
.modal-close:hover { color: var(--text-primary); }
.modal-body { padding: 20px; }
.modal-input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  background: var(--bg-glass);
  color: var(--text-primary);
  font-size: 14px;
  outline: none;
}
.modal-input:focus { border-color: var(--accent-blue); }
.btn-primary {
  padding: 8px 16px;
  border: 1px solid var(--accent-blue);
  border-radius: var(--radius-sm);
  background: rgba(74,158,255,0.15);
  color: var(--accent-blue);
  cursor: pointer;
  font-size: 13px;
  white-space: nowrap;
}
.btn-primary:hover { background: rgba(74,158,255,0.25); }
.btn-danger {
  padding: 4px 12px;
  border: 1px solid var(--accent-red);
  border-radius: var(--radius-sm);
  background: rgba(248,113,113,0.1);
  color: var(--accent-red);
  cursor: pointer;
  font-size: 12px;
}
.btn-danger:hover { background: rgba(248,113,113,0.2); }
.cat-list { display: flex; flex-direction: column; gap: 6px; }
.cat-row {
  display: flex; align-items: center; justify-content: space-between;
  padding: 8px 12px;
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
}
.cat-name { font-size: 14px; }
.empty-hint { color: var(--text-muted); text-align: center; padding: 20px 0; font-size: 14px; }
.msg { padding: 8px 12px; border-radius: var(--radius-sm); margin-bottom: 12px; font-size: 13px; }
.msg.success { background: rgba(74,222,128,0.1); color: var(--accent-green); }
.msg.error { background: rgba(248,113,113,0.1); color: var(--accent-red); }
</style>
