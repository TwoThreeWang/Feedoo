<script setup lang="ts">
import { BookOpen, Calendar, ExternalLink, User } from 'lucide-vue-next'
import { computed } from 'vue'
import { useRssStore } from '../stores/rss'

const store = useRssStore()

// 获取当前选中的订阅源信息
const currentFeed = computed(() => {
  if (!store.currentFeedId) return null
  return store.feeds.find(f => f.FeedID === store.currentFeedId)
})

// 获取当前选中的文章
const currentArticleInfo = computed(() => {
  if (!store.currentFeedId) return null
  // 从 articles 中找到当前正在阅读的文章
  // 这里简化处理，实际可以通过 store 跟踪
  return store.articles.find(a => a.title === store.currentArticle?.title)
})

// 格式化日期
const formatDate = (dateStr?: string) => {
  if (!dateStr) return ''
  const d = new Date(dateStr)
  return d.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

// 计算阅读时间（假设每分钟 300 字）
const readingTime = computed(() => {
  if (!store.currentArticle?.text_content) return ''
  const words = store.currentArticle.text_content.length
  const minutes = Math.ceil(words / 300)
  return `约 ${minutes} 分钟`
})

// 打开原文链接
const openOriginal = () => {
  if (currentArticleInfo.value?.link) {
    window.open(currentArticleInfo.value.link, '_blank')
  }
}
</script>

<template>
  <div class="article-reader">
    <!-- 加载中状态 -->
    <div v-if="store.loadingContent" class="loading-state">
      <div class="loading-spinner"></div>
      <span>正在提取文章内容...</span>
    </div>

    <!-- 文章内容 -->
    <div v-else-if="store.currentArticle" class="article-container">
      <!-- 文章头部信息 -->
      <header class="article-header">
        <!-- 来源信息 -->
        <div class="source-info" v-if="currentFeed">
          <img
            v-if="currentFeed.Feed?.IconURL"
            :src="currentFeed.Feed.IconURL"
            class="source-icon"
          />
          <span class="source-name">{{ currentFeed.Title }}</span>
        </div>

        <!-- 标题 -->
        <h1 class="article-title">{{ store.currentArticle.title }}</h1>

        <!-- 元信息栏 -->
        <div class="article-meta">
          <!-- 作者 -->
          <div v-if="store.currentArticle.byline" class="meta-item">
            <User :size="14" />
            <span>{{ store.currentArticle.byline }}</span>
          </div>

          <!-- 日期 -->
          <div v-if="currentArticleInfo?.published" class="meta-item">
            <Calendar :size="14" />
            <span>{{ formatDate(currentArticleInfo.published) }}</span>
          </div>

          <!-- 阅读时间 -->
          <div v-if="readingTime" class="meta-item">
            <BookOpen :size="14" />
            <span>{{ readingTime }}</span>
          </div>
        </div>

        <!-- 操作栏 -->
        <div class="article-actions">
          <button v-if="currentArticleInfo?.link" class="btn-action" @click="openOriginal">
            <ExternalLink :size="14" />
            <span>查看原文</span>
          </button>
        </div>
      </header>

      <!-- 摘要 -->
      <div v-if="store.currentArticle.excerpt" class="article-excerpt">
        {{ store.currentArticle.excerpt }}
      </div>

      <!-- 文章正文 -->
      <article class="article-content post-body" v-html="store.currentArticle.content"></article>

      <!-- 文章底部 -->
      <footer class="article-footer">
        <div class="footer-divider"></div>
        <p class="footer-text">— 阅读完毕 —</p>
        <button v-if="currentArticleInfo?.link" class="btn-original" @click="openOriginal">
          在原网站阅读完整内容
        </button>
      </footer>
    </div>

    <!-- 空状态 -->
    <div v-else class="empty-state">
      <div class="empty-icon">🐼</div>
      <h3>选择一篇文章开始阅读</h3>
      <p>从左侧列表中选择感兴趣的文章</p>
    </div>
  </div>
</template>

<style scoped>
.article-reader {
  height: 100vh;
  overflow-y: auto;
  background-color: var(--color-bg-card);
}

/* 加载状态 */
.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--color-text-secondary);
  gap: var(--space-md);
}

.loading-spinner {
  width: 32px;
  height: 32px;
  border: 3px solid var(--color-gray-200);
  border-top-color: var(--color-accent);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* 空状态 */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: var(--color-text-secondary);
  text-align: center;
}

.empty-icon {
  font-size: 4rem;
  margin-bottom: var(--space-md);
}

.empty-state h3 {
  margin: 0 0 var(--space-xs);
  color: var(--color-text-main);
  font-size: 1.2rem;
}

.empty-state p {
  margin: 0;
  font-size: 0.9rem;
}

/* 文章容器 */
.article-container {
  max-width: 720px;
  margin: 0 auto;
  padding: var(--space-lg) var(--space-md);
}

/* 文章头部 */
.article-header {
  margin-bottom: var(--space-lg);
  padding-bottom: var(--space-lg);
  border-bottom: 1px solid var(--color-border);
}

.source-info {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  margin-bottom: var(--space-md);
}

.source-icon {
  width: 20px;
  height: 20px;
  border-radius: 4px;
}

.source-name {
  font-size: 0.9rem;
  color: var(--color-accent);
  font-weight: 500;
}

.article-title {
  font-size: 1.8rem;
  font-weight: 700;
  line-height: 1.3;
  margin: 0 0 var(--space-md);
  color: var(--color-text-main);
}

.article-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-md);
  margin-bottom: var(--space-md);
}

.meta-item {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  color: var(--color-text-secondary);
  font-size: 0.85rem;
}

.article-actions {
  display: flex;
  gap: var(--space-sm);
}

.btn-action {
  display: flex;
  align-items: center;
  gap: var(--space-xs);
  padding: var(--space-xs) var(--space-sm);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  color: var(--color-text-secondary);
  font-size: 0.85rem;
  background: transparent;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-action:hover {
  border-color: var(--color-accent);
  color: var(--color-accent);
  background: rgba(74, 222, 128, 0.05);
}

/* 摘要 */
.article-excerpt {
  background: linear-gradient(135deg, var(--color-gray-50), var(--color-gray-100));
  border-left: 3px solid var(--color-accent);
  padding: var(--space-md);
  margin-bottom: var(--space-lg);
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
  color: var(--color-text-secondary);
  font-size: 0.95rem;
  line-height: 1.6;
  font-style: italic;
}

/* 文章正文 */
.article-content {
  line-height: 1.8;
  font-size: 1.05rem;
  color: var(--color-text-main);
}

/* 正文内容样式 */
.post-body :deep(p) {
  margin-bottom: 1.2em;
}

.post-body :deep(h1),
.post-body :deep(h2),
.post-body :deep(h3),
.post-body :deep(h4) {
  margin-top: 1.5em;
  margin-bottom: 0.8em;
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-main);
}

.post-body :deep(h2) {
  font-size: 1.4rem;
  padding-bottom: 0.3em;
  border-bottom: 1px solid var(--color-border);
}

.post-body :deep(h3) {
  font-size: 1.2rem;
}

/* Image Styling */
.post-body :deep(img) {
  display: block; /* Center by default with margin auto */
  max-width: 100%;
  height: auto;
  border-radius: var(--radius-md);
  margin: var(--space-md) auto; /* Center horizontally */
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.post-body :deep(a) {
  color: var(--color-accent-hover);
  text-decoration: none;
  border-bottom: 1px solid transparent;
  transition: border-color 0.2s;
}

.post-body :deep(a:hover) {
  border-bottom-color: var(--color-accent);
}

/* Blockquote Styling */
.post-body :deep(blockquote) {
  margin: var(--space-md) 0;
  padding: var(--space-md);
  background: var(--color-gray-50);
  border-left: 4px solid var(--color-accent); /* Thicker accent border */
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
  color: var(--color-text-secondary);
  font-style: italic;
}

.post-body :deep(blockquote p:last-child) {
  margin-bottom: 0;
}

/* Code Block Styling */
.post-body :deep(pre) {
  background: var(--color-gray-50); /* Light gray background */
  color: var(--color-text-main);
  padding: var(--space-md);
  border-radius: var(--radius-md);
  overflow-x: auto;
  font-size: 0.9rem;
  line-height: 1.5;
  margin: var(--space-md) 0;
  border: 1px solid var(--color-border); /* Subtle border */
}

/* Inline Code Styling */
.post-body :deep(code) {
  font-family: 'SF Mono', 'Fira Code', Consolas, monospace;
}

.post-body :deep(p code),
.post-body :deep(li code) {
  background: var(--color-gray-100);
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 0.9em;
  color: var(--color-accent-hover);
}

.post-body :deep(ul),
.post-body :deep(ol) {
  margin-bottom: 1.2em;
  padding-left: 1.5em;
}

.post-body :deep(li) {
  margin-bottom: 0.5em;
}

.post-body :deep(hr) {
  border: none;
  border-top: 1px solid var(--color-border);
  margin: var(--space-lg) 0;
}

/* Table Styling */
.post-body :deep(table) {
  width: 100%;
  border-collapse: collapse; /* Enforce global border collapse */
  margin: var(--space-md) 0;
  font-size: 0.95rem;
}

.post-body :deep(th),
.post-body :deep(td) {
  border: 1px solid var(--color-border);
  padding: var(--space-sm) var(--space-md);
  text-align: left;
}

.post-body :deep(th) {
  background: var(--color-gray-50);
  font-weight: 600;
}

.post-body :deep(tr:nth-child(even)) {
  background: var(--color-gray-50);
}

/* Video/Iframe Styling */
.post-body :deep(iframe) {
  width: 100%;
  aspect-ratio: 16 / 9; /* Modern aspect-ratio support */
  border: none;
  border-radius: var(--radius-md);
  margin: var(--space-md) 0;
}

/* 文章底部 */
.article-footer {
  margin-top: var(--space-lg);
  padding-top: var(--space-lg);
  text-align: center;
}

.footer-divider {
  width: 60px;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--color-gray-300), transparent);
  margin: 0 auto var(--space-md);
}

.footer-text {
  color: var(--color-text-secondary);
  font-size: 0.9rem;
  margin-bottom: var(--space-md);
}

.btn-original {
  display: inline-flex;
  align-items: center;
  gap: var(--space-xs);
  padding: var(--space-sm) var(--space-md);
  background: var(--color-gray-100);
  border: none;
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: 0.9rem;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-original:hover {
  background: var(--color-accent);
  color: white;
}

/* 响应式 */
@media (max-width: 768px) {
  .article-container {
    padding: var(--space-md);
  }

  .article-title {
    font-size: 1.5rem;
  }

  .article-meta {
    flex-direction: column;
    gap: var(--space-sm);
  }
}
</style>
