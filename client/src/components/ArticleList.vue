<script setup lang="ts">
import { CheckCheck } from 'lucide-vue-next'
import { useRssStore } from '../stores/rss'

const store = useRssStore()

const formatDate = (dateStr: string) => {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return d.toLocaleDateString()
}
</script>

<template>
  <div class="article-list">
    <div class="list-header">
      <span>文章列表</span>
      <button v-if="store.currentFeedId" class="mark-all" @click="store.markAllAsRead" title="Mark all read">
        <CheckCheck :size="18" />
      </button>
    </div>

    <div v-if="store.loadingStream" class="loading">Loading...</div>

    <div class="list-content">
      <div
        v-for="article in store.articles"
        :key="article.article_hash"
        class="article-item"
        :class="{ read: article.is_read, selected: store.currentArticleHash === article.article_hash }"
        @click="store.selectArticle(article)"
      >
        <div class="article-title">{{ article.title }}</div>
        <div class="article-meta">
          {{ formatDate(article.published) }}
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.article-list {
  height: 100vh;
  border-right: 1px solid var(--color-border);
  display: flex;
  flex-direction: column;
  background-color: var(--color-bg-card);
}
.list-header {
  height: 50px;
  border-bottom: 1px solid var(--color-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 var(--space-md);
  font-weight: 500;
}
.mark-all {
  color: var(--color-text-secondary);
}
.mark-all:hover {
  color: var(--color-accent);
}

.list-content {
  flex: 1;
  overflow-y: auto;
}

.loading {
  padding: var(--space-md);
  text-align: center;
  color: var(--color-text-secondary);
}

.article-item {
  padding: var(--space-md);
  border-bottom: 1px solid var(--color-gray-100);
  cursor: pointer;
  transition: background-color 0.2s;
}
.article-item:hover {
  background-color: var(--color-gray-50);
}
.article-item.selected {
  background-color: var(--color-accent-light);
}
.article-item.read .article-title {
  color: var(--color-text-secondary);
}
.article-title {
  font-weight: 500;
  margin-bottom: var(--space-xs);
  line-height: 1.4;
}
.article-meta {
  font-size: 0.8rem;
  color: var(--color-text-secondary);
}
</style>
