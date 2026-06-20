<script setup>
import { ref, onMounted } from 'vue'

const emit = defineEmits(['close', 'created'])

const name = ref('')
const targetPath = ref('')
const category = ref('')
const allCategories = ref([''])
const msg = ref('')
const msgType = ref('')
const submitting = ref(false)

onMounted(async () => {
  allCategories.value = await window.go.main.App.GetAllCategoryNames()
})

async function submit() {
  if (!targetPath.value.trim()) {
    msg.value = '请填写目标路径'
    msgType.value = 'error'
    return
  }
  submitting.value = true
  msg.value = ''
  try {
    const err = await window.go.main.App.AddShortcutManually(
      name.value.trim(),
      targetPath.value.trim(),
      category.value
    )
    if (err) {
      msg.value = err
      msgType.value = 'error'
    } else {
      emit('created')
      emit('close')
    }
  } catch (e) {
    msg.value = '添加失败: ' + e.message
    msgType.value = 'error'
  } finally {
    submitting.value = false
  }
}

function handleFileSelected(e) {
  const file = e.target.files?.[0]
  if (file) {
    targetPath.value = file.path || file.name
  }
}
</script>

<template>
  <div class="overlay" @click.self="emit('close')">
    <div class="dialog">
      <div class="dialog-header">
        <span>➕ 新建快捷方式</span>
        <button class="close-btn" @click="emit('close')">✕</button>
      </div>

      <div class="dialog-body">
        <div class="field">
          <label>名称 <span class="hint">（留空自动从路径提取）</span></label>
          <input v-model="name" class="input" placeholder="快捷方式名称" />
        </div>

        <div class="field">
          <label>目标路径 <span class="required">*</span></label>
          <div style="display: flex; gap: 6px;">
            <input
              v-model="targetPath"
              class="input"
              placeholder="C:\Program Files\...\app.exe 或拖拽文件到此处"
              style="flex: 1;"
            />
            <label class="btn-browse">
              📁 浏览
              <input type="file" style="display:none" @change="handleFileSelected" />
            </label>
          </div>
        </div>

        <div class="field">
          <label>分类</label>
          <select v-model="category" class="input">
            <option value="">自动识别</option>
            <option v-for="cat in allCategories" :key="cat" :value="cat">{{ cat }}</option>
          </select>
        </div>

        <div v-if="msg" class="msg" :class="msgType">{{ msg }}</div>
      </div>

      <div class="dialog-footer">
        <button class="btn" @click="emit('close')">取消</button>
        <button class="btn primary" :disabled="submitting" @click="submit">
          {{ submitting ? '添加中...' : '✅ 添加' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.overlay {
  position: fixed; inset: 0; z-index: 2000;
  background: rgba(0,0,0,0.5);
  display: flex; align-items: center; justify-content: center;
}
.dialog {
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-lg);
  width: 480px;
  box-shadow: var(--shadow-lg);
  overflow: hidden;
}
.dialog-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 16px 20px; border-bottom: 1px solid var(--border-color);
  font-size: 16px; font-weight: 600;
}
.close-btn { background: none; border: none; color: var(--text-muted); cursor: pointer; font-size: 18px; }
.close-btn:hover { color: var(--text-primary); }
.dialog-body { padding: 20px; display: flex; flex-direction: column; gap: 14px; }
.dialog-footer {
  display: flex; gap: 8px; justify-content: flex-end;
  padding: 16px 20px; border-top: 1px solid var(--border-color);
}
.field label { display: block; font-size: 13px; color: var(--text-secondary); margin-bottom: 4px; }
.field .hint { color: var(--text-muted); font-weight: normal; font-size: 12px; }
.field .required { color: var(--accent-red); }
.input {
  width: 100%; padding: 8px 12px;
  border: 1px solid var(--border-color); border-radius: var(--radius-sm);
  background: var(--bg-glass); color: var(--text-primary);
  font-size: 14px; outline: none;
}
.input:focus { border-color: var(--accent-blue); }
select.input { cursor: pointer; }
.btn {
  padding: 8px 16px; border: 1px solid var(--border-color); border-radius: var(--radius-sm);
  background: var(--bg-glass); color: var(--text-secondary); cursor: pointer; font-size: 13px;
}
.btn:hover { background: var(--bg-card-hover); color: var(--text-primary); }
.btn.primary { background: rgba(74,158,255,0.15); color: var(--accent-blue); border-color: var(--accent-blue); }
.btn.primary:hover { background: rgba(74,158,255,0.25); }
.btn.primary:disabled { opacity: 0.5; cursor: not-allowed; }
.btn-browse {
  padding: 8px 14px; border: 1px solid var(--border-color); border-radius: var(--radius-sm);
  background: var(--bg-glass); color: var(--text-secondary); cursor: pointer; font-size: 13px;
  white-space: nowrap; display: flex; align-items: center; gap: 4px;
}
.btn-browse:hover { background: var(--bg-card-hover); color: var(--text-primary); }
.msg { padding: 8px 12px; border-radius: var(--radius-sm); font-size: 13px; }
.msg.error { background: rgba(248,113,113,0.1); color: var(--accent-red); }
</style>
