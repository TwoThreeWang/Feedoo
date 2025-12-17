<script setup lang="ts">
import { X } from 'lucide-vue-next';
import { computed, ref, watch } from 'vue';
import { useRssStore } from '../stores/rss';

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const store = useRssStore()

const feedUrl = ref('')
const selectedCategory = ref('')
const newCategory = ref('')
const isCustomCategory = ref(false)
const loading = ref(false)
const error = ref('')

// 重置表单
watch(() => props.visible, (val) => {
  if (val) {
    feedUrl.value = ''
    selectedCategory.value = ''
    newCategory.value = ''
    isCustomCategory.value = false
    error.value = ''
  }
})

// 最终使用的分类
const finalCategory = computed(() => {
  return isCustomCategory.value ? newCategory.value : selectedCategory.value
})

const handleSubmit = async () => {
  if (!feedUrl.value.trim()) {
    error.value = '请输入 RSS 订阅地址'
    return
  }

  loading.value = true
  error.value = ''

  try {
    await store.addSubscription(feedUrl.value.trim(), finalCategory.value || undefined)
    emit('close')
  } catch (e: any) {
    error.value = e.response?.data?.error || '添加订阅失败'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="modal-overlay" @click.self="emit('close')">
      <div class="modal-content">
        <div class="modal-header">
          <h3>添加订阅</h3>
          <button class="btn-close" @click="emit('close')">
            <X :size="20" />
          </button>
        </div>

        <div class="modal-body">
          <!-- RSS 地址输入 -->
          <div class="form-group">
            <label>RSS 订阅地址</label>
            <input
              v-model="feedUrl"
              type="url"
              placeholder="https://example.com/feed.xml"
              @keyup.enter="handleSubmit"
            />
          </div>

          <!-- 分类选择 -->
          <div class="form-group">
            <label>分类（可选）</label>
            <div class="category-selector">
              <!-- 已有分类选择 -->
              <div v-if="store.categories.length > 0 && !isCustomCategory" class="category-chips">
                <button
                  v-for="cat in store.categories"
                  :key="cat"
                  class="chip"
                  :class="{ active: selectedCategory === cat }"
                  @click="selectedCategory = selectedCategory === cat ? '' : cat"
                >
                  {{ cat }}
                </button>
              </div>

              <!-- 切换到自定义分类 -->
              <div class="category-toggle">
                <label class="toggle-label">
                  <input type="checkbox" v-model="isCustomCategory" />
                  <span>{{ store.categories.length > 0 ? '输入新分类' : '添加分类' }}</span>
                </label>
              </div>

              <!-- 自定义分类输入 -->
              <input
                v-if="isCustomCategory"
                v-model="newCategory"
                type="text"
                placeholder="输入新分类名称"
                class="new-category-input"
              />
            </div>
          </div>

          <!-- 错误提示 -->
          <div v-if="error" class="error-msg">{{ error }}</div>
        </div>

        <div class="modal-footer">
          <button class="btn-cancel" @click="emit('close')">取消</button>
          <button class="btn-confirm" :disabled="loading" @click="handleSubmit">
            {{ loading ? '添加中...' : '确认添加' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: var(--color-bg-card);
  border-radius: var(--radius-md);
  width: 90%;
  max-width: 450px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-md);
  border-bottom: 1px solid var(--color-border);
}

.modal-header h3 {
  margin: 0;
  font-size: 1.1rem;
  color: var(--color-text-main);
}

.btn-close {
  color: var(--color-text-secondary);
  padding: var(--space-xs);
  border-radius: var(--radius-sm);
}
.btn-close:hover {
  background: var(--color-gray-100);
  color: var(--color-text-main);
}

.modal-body {
  padding: var(--space-md);
}

.form-group {
  margin-bottom: var(--space-md);
}

.form-group label {
  display: block;
  margin-bottom: var(--space-xs);
  font-size: 0.9rem;
  color: var(--color-text-secondary);
}

.form-group input[type="url"],
.form-group input[type="text"] {
  width: 100%;
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  font-size: 0.95rem;
  transition: border-color 0.2s;
}

.form-group input:focus {
  outline: none;
  border-color: var(--color-accent);
}

.category-selector {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.category-chips {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-xs);
}

.chip {
  padding: var(--space-xs) var(--space-sm);
  border: 1px solid var(--color-border);
  border-radius: 999px;
  font-size: 0.85rem;
  color: var(--color-text-secondary);
  background: transparent;
  cursor: pointer;
  transition: all 0.2s;
}

.chip:hover {
  border-color: var(--color-accent);
  color: var(--color-accent);
}

.chip.active {
  background: var(--color-accent);
  border-color: var(--color-accent);
  color: white;
}

.category-toggle {
  display: flex;
  align-items: center;
}

.toggle-label {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  font-size: 0.85rem;
  color: var(--color-text-secondary);
  cursor: pointer;
}

.toggle-label input {
  accent-color: var(--color-accent);
}

.new-category-input {
  width: 100%;
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  font-size: 0.95rem;
}

.error-msg {
  color: #ef4444;
  font-size: 0.85rem;
  margin-top: var(--space-sm);
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-sm);
  padding: var(--space-md);
  border-top: 1px solid var(--color-border);
}

.btn-cancel,
.btn-confirm {
  padding: var(--space-sm) var(--space-md);
  border-radius: var(--radius-sm);
  font-size: 0.9rem;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-cancel {
  color: var(--color-text-secondary);
  background: transparent;
  border: 1px solid var(--color-border);
}
.btn-cancel:hover {
  background: var(--color-gray-100);
}

.btn-confirm {
  background: var(--color-accent);
  color: white;
  border: none;
}
.btn-confirm:hover:not(:disabled) {
  background: var(--color-accent-hover);
}
.btn-confirm:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
