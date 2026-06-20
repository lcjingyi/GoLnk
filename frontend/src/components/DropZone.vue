<script setup>
import { ref } from 'vue'

const isDragOver = ref(false)

function onDragOver(e) {
  e.preventDefault()
  isDragOver.value = true
}

function onDragLeave() {
  isDragOver.value = false
}

function onDrop(e) {
  e.preventDefault()
  isDragOver.value = false
  // 可以在这里处理文件拖放，后面扩展
}
</script>

<template>
  <div
    class="drop-zone"
    :class="{ dragover: isDragOver }"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop"
  >
    <div class="drop-icon">📥</div>
    <div class="drop-text">拖拽快捷方式到此处添加</div>
    <div class="drop-hint">支持 .lnk 文件拖放</div>
  </div>
</template>
