<script setup lang="ts">
import { ChevronDown, ChevronRight, FolderOpen, List, LogOut, Plus, Settings } from 'lucide-vue-next'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useRssStore } from '../stores/rss'
import AddSubscriptionModal from './AddSubscriptionModal.vue'
import SubscriptionManagerModal from './SubscriptionManagerModal.vue'

const router = useRouter()
const store = useRssStore()
const authStore = useAuthStore()

// 模态框状态
const showAddModal = ref(false)
const showManagerModal = ref(false)

// 分类折叠状态
const collapsedCategories = ref<Set<string>>(new Set())

onMounted(() => {
  store.loadFeeds()
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

const toggleCategory = (category: string) => {
  if (collapsedCategories.value.has(category)) {
    collapsedCategories.value.delete(category)
  } else {
    collapsedCategories.value.add(category)
  }
}
</script>

<template>
  <aside class="app-sidebar">
    <div class="logo">
      <span>🐼</span> Feedoo
    </div>

    <div class="actions">
      <button class="btn-add" @click="showAddModal = true">
        <Plus :size="16" /> 添加订阅
      </button>
      <button class="btn-manage" @click="showManagerModal = true" title="管理订阅">
        <Settings :size="16" />
      </button>
    </div>

    <nav class="feed-list">
      <!-- 有分类的订阅 -->
      <template v-for="(subs, category) in store.feedsByCategory" :key="category">
        <div v-if="category" class="category-section">
          <!-- 分类标题（可折叠） -->
          <div class="category-header" @click="toggleCategory(String(category))">
            <component
              :is="collapsedCategories.has(String(category)) ? ChevronRight : ChevronDown"
              :size="14"
            />
            <FolderOpen :size="14" />
            <span class="category-name">{{ category }}</span>
            <span class="category-count">{{ subs.length }}</span>
          </div>

          <!-- 分类下的订阅 -->
          <div v-show="!collapsedCategories.has(String(category))" class="category-feeds">
            <div
              v-for="sub in subs"
              :key="sub.FeedID"
              class="nav-item"
              :class="{ active: store.currentFeedId === sub.FeedID }"
              @click="store.selectFeed(sub.FeedID)"
            >
              <span v-if="sub.Feed?.IconURL" class="icon">
                <img :src="sub.Feed.IconURL" />
              </span>
              <List v-else :size="16" />
              <span class="title">{{ sub.Title }}</span>
            </div>
          </div>
        </div>
      </template>

      <!-- 未分类的订阅（直接显示在根级别） -->
      <template v-if="store.feedsByCategory['']">
        <div
          v-for="sub in store.feedsByCategory['']"
          :key="sub.FeedID"
          class="nav-item"
          :class="{ active: store.currentFeedId === sub.FeedID }"
          @click="store.selectFeed(sub.FeedID)"
        >
          <span v-if="sub.Feed?.IconURL" class="icon">
            <img :src="sub.Feed.IconURL" />
          </span>
          <List v-else :size="16" />
          <span class="title">{{ sub.Title }}</span>
        </div>
      </template>
    </nav>

    <div class="user-bar">
      <span class="username">{{ authStore.user?.username || '用户' }}</span>
      <button class="btn-logout" @click="handleLogout" title="登出">
        <LogOut :size="16" />
      </button>
    </div>

    <!-- 模态框 -->
    <AddSubscriptionModal :visible="showAddModal" @close="showAddModal = false" />
    <SubscriptionManagerModal :visible="showManagerModal" @close="showManagerModal = false" />
  </aside>
</template>

<style scoped>
.app-sidebar {
  width: 100%;
  height: 100vh;
  background-color: var(--color-bg-sidebar);
  border-right: 1px solid var(--color-border);
  display: flex;
  flex-direction: column;
}

.logo {
  padding: var(--space-md);
  font-weight: bold;
  font-size: 1.2rem;
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.actions {
  padding: 0 var(--space-md) var(--space-sm);
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.btn-add {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  color: var(--color-text-secondary);
  font-size: 0.9rem;
  flex: 1;
}
.btn-add:hover {
  color: var(--color-text-main);
}

.btn-manage {
  color: var(--color-text-secondary);
  padding: var(--space-xs);
  border-radius: var(--radius-sm);
}
.btn-manage:hover {
  color: var(--color-accent);
  background: rgba(0, 0, 0, 0.05);
}

.feed-list {
  flex: 1;
  overflow-y: auto;
  padding: 0 var(--space-sm);
}

/* 分类部分 */
.category-section {
  margin-bottom: var(--space-sm);
}

.category-header {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  padding: var(--space-xs) var(--space-sm);
  cursor: pointer;
  border-radius: var(--radius-sm);
  color: var(--color-text-secondary);
  font-size: 0.85rem;
  user-select: none;
}

.category-header:hover {
  background: rgba(0, 0, 0, 0.03);
  color: var(--color-text-main);
}

.category-name {
  flex: 1;
  font-weight: 500;
}

.category-count {
  font-size: 0.75rem;
  color: var(--color-gray-400);
  background: var(--color-gray-200);
  padding: 1px 6px;
  border-radius: 999px;
}

.category-feeds {
  padding-left: var(--space-md);
}

/* 订阅项 */
.nav-item {
  padding: var(--space-sm) var(--space-sm);
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  color: var(--color-text-secondary);
  border-radius: var(--radius-sm);
  margin: 1px 0;
}

.nav-item:hover {
  background-color: rgba(0, 0, 0, 0.05);
  color: var(--color-text-main);
}

.nav-item.active {
  background-color: var(--color-white);
  color: var(--color-accent-hover);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.icon img {
  width: 16px;
  height: 16px;
  border-radius: 2px;
}

.title {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 0.9rem;
}

.user-bar {
  padding: var(--space-md);
  border-top: 1px solid var(--color-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.username {
  color: var(--color-text-secondary);
  font-size: 0.9rem;
}

.btn-logout {
  color: var(--color-text-secondary);
}
.btn-logout:hover {
  color: #ef4444;
}
</style>
