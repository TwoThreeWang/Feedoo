<script setup lang="ts">
import { Edit2, FolderOpen, Trash2, X } from 'lucide-vue-next';
import { ref, watch } from 'vue';
import type { Subscription } from '../api';
import { useRssStore } from '../stores/rss';

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const store = useRssStore()

// 编辑状态
const editingFeed = ref<Subscription | null>(null)
const editTitle = ref('')
const editCategory = ref('')
const isCustomCategory = ref(false)
const newCategory = ref('')
const saving = ref(false)

// 重置状态
watch(() => props.visible, (val) => {
  if (val) {
    editingFeed.value = null
    editTitle.value = ''
    editCategory.value = ''
    isCustomCategory.value = false
    newCategory.value = ''
  }
})

// 开始编辑
const startEdit = (sub: Subscription) => {
  editingFeed.value = sub
  editTitle.value = sub.Title
  editCategory.value = sub.Category || ''
  isCustomCategory.value = false
  newCategory.value = ''
}

// 取消编辑
const cancelEdit = () => {
  editingFeed.value = null
}

// 保存编辑
const saveEdit = async () => {
  if (!editingFeed.value) return

  const finalCat = isCustomCategory.value ? newCategory.value : editCategory.value
  saving.value = true

  try {
    await store.updateSubscription(
      editingFeed.value.FeedID,
      editTitle.value || undefined,
      finalCat
    )
    editingFeed.value = null
  } catch (e) {
    console.error('保存失败', e)
  } finally {
    saving.value = false
  }
}

// 删除订阅
const handleDelete = async (feedId: number) => {
  if (confirm('确定要取消订阅吗？')) {
    await store.removeFeed(feedId)
    if (editingFeed.value?.FeedID === feedId) {
      editingFeed.value = null
    }
  }
}
</script>

<template>
  <Teleport to="body">
    <div v-if="visible" class="modal-overlay" @click.self="emit('close')">
      <div class="modal-content">
        <div class="modal-header">
          <h3>订阅源管理</h3>
          <button class="btn-close" @click="emit('close')">
            <X :size="20" />
          </button>
        </div>

        <div class="modal-body">
          <!-- 无订阅时 -->
          <div v-if="store.feeds.length === 0" class="empty-state">
            暂无订阅源
          </div>

          <!-- 订阅列表，按分类分组 -->
          <div v-else class="subscriptions-list">
            <!-- 有分类的 -->
            <template v-for="(subs, category) in store.feedsByCategory" :key="category">
              <div v-if="category" class="category-group">
                <div class="category-header">
                  <FolderOpen :size="14" />
                  <span>{{ category }}</span>
                </div>
                <div class="category-feeds">
                  <div
                    v-for="sub in subs"
                    :key="sub.FeedID"
                    class="feed-item"
                    :class="{ editing: editingFeed?.FeedID === sub.FeedID }"
                  >
                    <!-- 编辑模式 -->
                    <template v-if="editingFeed?.FeedID === sub.FeedID">
                      <div class="edit-form">
                        <div class="form-row">
                          <label>标题</label>
                          <input v-model="editTitle" type="text" />
                        </div>
                        <div class="form-row">
                          <label>分类</label>
                          <div class="category-edit">
                            <select v-if="!isCustomCategory" v-model="editCategory">
                              <option value="">无分类</option>
                              <option v-for="cat in store.categories" :key="cat" :value="cat">
                                {{ cat }}
                              </option>
                            </select>
                            <input
                              v-else
                              v-model="newCategory"
                              type="text"
                              placeholder="新分类名称"
                            />
                            <label class="toggle-new">
                              <input type="checkbox" v-model="isCustomCategory" />
                              新分类
                            </label>
                          </div>
                        </div>
                        <div class="edit-actions">
                          <button class="btn-save" :disabled="saving" @click="saveEdit">
                            {{ saving ? '保存中...' : '保存' }}
                          </button>
                          <button class="btn-cancel-edit" @click="cancelEdit">取消</button>
                        </div>
                      </div>
                    </template>
                    <!-- 查看模式 -->
                    <template v-else>
                      <img
                        v-if="sub.Feed?.IconURL"
                        :src="sub.Feed.IconURL"
                        class="feed-icon"
                      />
                      <span class="feed-title">{{ sub.Title }}</span>
                      <div class="feed-actions">
                        <button @click="startEdit(sub)" title="编辑">
                          <Edit2 :size="14" />
                        </button>
                        <button @click="handleDelete(sub.FeedID)" title="删除">
                          <Trash2 :size="14" />
                        </button>
                      </div>
                    </template>
                  </div>
                </div>
              </div>
            </template>

            <!-- 无分类的 -->
            <div v-if="store.feedsByCategory['']" class="uncategorized-feeds">
              <div class="category-header uncategorized">
                <span>未分类</span>
              </div>
              <div class="category-feeds">
                <div
                  v-for="sub in store.feedsByCategory['']"
                  :key="sub.FeedID"
                  class="feed-item"
                  :class="{ editing: editingFeed?.FeedID === sub.FeedID }"
                >
                  <!-- 编辑模式 -->
                  <template v-if="editingFeed?.FeedID === sub.FeedID">
                    <div class="edit-form">
                      <div class="form-row">
                        <label>标题</label>
                        <input v-model="editTitle" type="text" />
                      </div>
                      <div class="form-row">
                        <label>分类</label>
                        <div class="category-edit">
                          <select v-if="!isCustomCategory" v-model="editCategory">
                            <option value="">无分类</option>
                            <option v-for="cat in store.categories" :key="cat" :value="cat">
                              {{ cat }}
                            </option>
                          </select>
                          <input
                            v-else
                            v-model="newCategory"
                            type="text"
                            placeholder="新分类名称"
                          />
                          <label class="toggle-new">
                            <input type="checkbox" v-model="isCustomCategory" />
                            新分类
                          </label>
                        </div>
                      </div>
                      <div class="edit-actions">
                        <button class="btn-save" :disabled="saving" @click="saveEdit">
                          {{ saving ? '保存中...' : '保存' }}
                        </button>
                        <button class="btn-cancel-edit" @click="cancelEdit">取消</button>
                      </div>
                    </div>
                  </template>
                  <!-- 查看模式 -->
                  <template v-else>
                    <img
                      v-if="sub.Feed?.IconURL"
                      :src="sub.Feed.IconURL"
                      class="feed-icon"
                    />
                    <span class="feed-title">{{ sub.Title }}</span>
                    <div class="feed-actions">
                      <button @click="startEdit(sub)" title="编辑">
                        <Edit2 :size="14" />
                      </button>
                      <button @click="handleDelete(sub.FeedID)" title="删除">
                        <Trash2 :size="14" />
                      </button>
                    </div>
                  </template>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="modal-footer">
          <button class="btn-close-modal" @click="emit('close')">关闭</button>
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
  max-width: 500px;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-md);
  border-bottom: 1px solid var(--color-border);
  flex-shrink: 0;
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
  overflow-y: auto;
  flex: 1;
}

.empty-state {
  text-align: center;
  color: var(--color-text-secondary);
  padding: var(--space-lg);
}

.subscriptions-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.category-group,
.uncategorized-feeds {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.category-header {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  font-size: 0.85rem;
  font-weight: 500;
  color: var(--color-text-secondary);
  padding: var(--space-xs) 0;
}

.category-header.uncategorized {
  color: var(--color-gray-400);
}

.category-feeds {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
  padding-left: var(--space-md);
}

.feed-item {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  padding: var(--space-sm);
  border-radius: var(--radius-sm);
  background: var(--color-gray-50);
}

.feed-item.editing {
  background: var(--color-gray-100);
  flex-direction: column;
  align-items: stretch;
}

.feed-icon {
  width: 16px;
  height: 16px;
  border-radius: 2px;
  flex-shrink: 0;
}

.feed-title {
  flex: 1;
  font-size: 0.9rem;
  color: var(--color-text-main);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.feed-actions {
  display: flex;
  gap: var(--space-xs);
}

.feed-actions button {
  color: var(--color-text-secondary);
  padding: 2px;
}
.feed-actions button:hover {
  color: var(--color-accent);
}

.edit-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  width: 100%;
}

.form-row {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.form-row label {
  font-size: 0.8rem;
  color: var(--color-text-secondary);
}

.form-row input,
.form-row select {
  padding: var(--space-sm);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  font-size: 0.9rem;
}

.category-edit {
  display: flex;
  gap: var(--space-sm);
  align-items: center;
  flex-wrap: wrap;
}

.category-edit select,
.category-edit input {
  flex: 1;
  min-width: 120px;
}

.toggle-new {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  font-size: 0.8rem;
  color: var(--color-text-secondary);
  cursor: pointer;
  white-space: nowrap;
}

.toggle-new input {
  accent-color: var(--color-accent);
}

.edit-actions {
  display: flex;
  gap: var(--space-sm);
  justify-content: flex-end;
  margin-top: var(--space-xs);
}

.btn-save,
.btn-cancel-edit {
  padding: var(--space-xs) var(--space-sm);
  border-radius: var(--radius-sm);
  font-size: 0.85rem;
  cursor: pointer;
}

.btn-save {
  background: var(--color-accent);
  color: white;
  border: none;
}
.btn-save:hover:not(:disabled) {
  background: var(--color-accent-hover);
}
.btn-save:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-cancel-edit {
  background: transparent;
  border: 1px solid var(--color-border);
  color: var(--color-text-secondary);
}
.btn-cancel-edit:hover {
  background: var(--color-gray-100);
}

.modal-footer {
  padding: var(--space-md);
  border-top: 1px solid var(--color-border);
  display: flex;
  justify-content: flex-end;
  flex-shrink: 0;
}

.btn-close-modal {
  padding: var(--space-sm) var(--space-md);
  border-radius: var(--radius-sm);
  background: var(--color-gray-100);
  color: var(--color-text-main);
  font-size: 0.9rem;
  border: none;
  cursor: pointer;
}
.btn-close-modal:hover {
  background: var(--color-gray-200);
}
</style>
