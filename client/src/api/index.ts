import axios from 'axios'

const api = axios.create({
    baseURL: 'http://localhost:8080/api',
    timeout: 60000,
})

// Token Interceptor - 自动附加 Authorization Header
api.interceptors.request.use((config) => {
    const token = localStorage.getItem('feedoo_token')
    if (token) {
        config.headers.Authorization = `Bearer ${token}`
    }
    return config
})

// Response Interceptor - 处理 401 错误
api.interceptors.response.use(
    (response) => response,
    (error) => {
        if (error.response?.status === 401) {
            localStorage.removeItem('feedoo_token')
            window.location.href = '/login'
        }
        return Promise.reject(error)
    }
)

// ========== Types ==========
export interface User {
    id: number
    username: string
}

export interface AuthResponse {
    token: string
    user: User
}

export interface Subscription {
    UserID: number
    FeedID: number
    Title: string
    Category: string
    Feed: Feed
    unread_count?: number
}

export interface Feed {
    ID: number
    URL: string
    Title: string
    IconURL: string
}

export interface Article {
    title: string
    link: string
    guid: string
    published: string
    article_hash: string
    is_read: boolean
}

export interface EnrichedFeed {
    title: string
    items: Article[]
}

export interface ReadabilityContent {
    title: string
    content: string
    text_content: string
    excerpt: string
    byline: string
}

// ========== Auth API ==========
export const register = async (username: string, password: string) => {
    const res = await api.post<AuthResponse>('/auth/register', { username, password })
    return res.data
}

export const login = async (username: string, password: string) => {
    const res = await api.post<AuthResponse>('/auth/login', { username, password })
    return res.data
}

// ========== Feed API ==========
export const getFeeds = async () => {
    const res = await api.get<Subscription[]>('/feeds')
    return res.data
}

export const addFeed = async (url: string, category?: string) => {
    const res = await api.post<Subscription>('/feeds', { url, category })
    return res.data
}

export const updateSubscription = async (feedId: number, title?: string, category?: string) => {
    await api.put(`/feeds/${feedId}`, { title, category })
}

export const deleteFeed = async (feedId: number) => {
    await api.delete(`/feeds/${feedId}`)
}

export const getCategories = async () => {
    const res = await api.get<string[]>('/categories')
    return res.data
}

export const getStream = async (feedId: number) => {
    const res = await api.get<EnrichedFeed>(`/proxy/stream?feed_id=${feedId}`)
    return res.data
}

export const getReadability = async (url: string) => {
    const res = await api.get<ReadabilityContent>(`/proxy/readability?url=${encodeURIComponent(url)}`)
    return res.data
}

export const markRead = async (articleHash: string, publishAt?: string) => {
    await api.post('/mark/read', { article_hash: articleHash, publish_at: publishAt })
}

export const markAllRead = async (feedId: number) => {
    await api.post('/mark/all-read', { feed_id: feedId })
}

