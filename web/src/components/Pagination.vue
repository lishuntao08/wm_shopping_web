<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const props = defineProps<{ page: number; total: number; pageSize?: number }>()
const emit = defineEmits<{ (e: 'change', page: number): void }>()
const { t } = useI18n()

const pageSize = props.pageSize ?? 12
const pages = Math.max(1, Math.ceil(props.total / pageSize))

function go(p: number) {
  if (p < 1 || p > pages || p === props.page) return
  emit('change', p)
}
</script>

<template>
  <div class="pager" v-if="pages > 1">
    <button :disabled="page <= 1" @click="go(page - 1)">‹</button>
    <span class="info">{{ t('common.page') }} {{ page }} {{ t('common.of') }} {{ pages }}</span>
    <button :disabled="page >= pages" @click="go(page + 1)">›</button>
  </div>
</template>

<style scoped>
.pager {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin: 24px 0;
}
.pager button {
  width: 36px;
  height: 36px;
  border: 1px solid #d1d5db;
  background: #fff;
  border-radius: 8px;
  cursor: pointer;
  font-size: 18px;
}
.pager button:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
.info {
  font-size: 14px;
  color: #374151;
}
</style>
