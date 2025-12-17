import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as api from '../api'

export const useRssStore = defineStore('rss', () => {
    // State
    const feeds = ref<api.Subscription[]>([])
    const currentFeedId = ref<number | null>(null)
    const articles = ref<api.Article[]>([])
    const currentArticle = ref<api.ReadabilityContent | null>(null)
    const currentArticleHash = ref<string | null>(null)

    const loadingFeeds = ref(false)
    const loadingStream = ref(false)
    const loadingContent = ref(false)

    // Computed - 从订阅中获取唯一分类列表
    const categories = computed(() => {
        const cats = new Set<string>()
        feeds.value.forEach(f => {
            if (f.Category) cats.add(f.Category)
        })
        return Array.from(cats).sort()
    })

    // Computed - 按分类分组的订阅，未分类的放在特殊键 '' 下
    const feedsByCategory = computed(() => {
        const grouped: Record<string, api.Subscription[]> = {}
        feeds.value.forEach(f => {
            const cat = f.Category || ''
            if (!grouped[cat]) grouped[cat] = []
            grouped[cat].push(f)
        })
        return grouped
    })

    // Actions
    const loadFeeds = async () => {
        loadingFeeds.value = true
        try {
            feeds.value = await api.getFeeds()
        } finally {
            loadingFeeds.value = false
        }
    }

    const addSubscription = async (url: string, category?: string) => {
        const newSub = await api.addFeed(url, category)
        feeds.value.push(newSub)
    }

    const updateSubscription = async (feedId: number, title?: string, category?: string) => {
        await api.updateSubscription(feedId, title, category)
        const sub = feeds.value.find(f => f.FeedID === feedId)
        if (sub) {
            if (title) sub.Title = title
            if (category !== undefined) sub.Category = category
        }
    }

    const removeFeed = async (feedId: number) => {
        await api.deleteFeed(feedId)
        feeds.value = feeds.value.filter(f => f.FeedID !== feedId)
        if (currentFeedId.value === feedId) {
            currentFeedId.value = null
            articles.value = []
            currentArticle.value = null
        }
    }

    const selectFeed = async (feedId: number) => {
        currentFeedId.value = feedId
        currentArticle.value = null
        currentArticleHash.value = null
        articles.value = []
        loadingStream.value = true
        try {
            const data = await api.getStream(feedId)
            articles.value = data.items
        } finally {
            loadingStream.value = false
        }
    }

    const selectArticle = async (article: api.Article) => {
        currentArticleHash.value = article.article_hash
        const idx = articles.value.findIndex(a => a.article_hash === article.article_hash)
        if (idx !== -1 && articles.value[idx]) {
            if (!articles.value[idx].is_read) {
                articles.value[idx].is_read = true
                api.markRead(article.article_hash, article.published)
            }
        }

        currentArticle.value = null
        loadingContent.value = true
        try {
            const content = await api.getReadability(article.link)
            currentArticle.value = content
        } finally {
            loadingContent.value = false
        }
    }

    const markAllAsRead = async () => {
        if (currentFeedId.value === null) return
        articles.value.forEach(a => a.is_read = true)
        await api.markAllRead(currentFeedId.value)
    }

    return {
        feeds,
        currentFeedId,
        articles,
        currentArticle,
        currentArticleHash,
        loadingFeeds,
        loadingStream,
        loadingContent,
        categories,
        feedsByCategory,
        loadFeeds,
        addSubscription,
        updateSubscription,
        removeFeed,
        selectFeed,
        selectArticle,
        markAllAsRead
    }
})
