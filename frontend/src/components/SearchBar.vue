<script setup>
import { ref } from 'vue'

const props = defineProps({
  modelValue: { type: String, default: '' }
})
const emit = defineEmits(['update:modelValue'])

const inputRef = ref(null)

function onInput(e) {
  emit('update:modelValue', e.target.value)
}
</script>

<template>
  <div class="search-box">
    <span class="search-icon">🔍</span>
    <input
      ref="inputRef"
      type="text"
      placeholder="搜索快捷方式名称或路径..."
      :value="modelValue"
      @input="onInput"
    />
  </div>
</template>
