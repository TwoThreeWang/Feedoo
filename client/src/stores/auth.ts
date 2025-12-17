import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import * as api from '../api'

export const useAuthStore = defineStore('auth', () => {
    // State
    const token = ref<string | null>(localStorage.getItem('feedoo_token'))
    const user = ref<api.User | null>(null)

    // Getters
    const isLoggedIn = computed(() => !!token.value)

    // Actions
    const setAuth = (authResponse: api.AuthResponse) => {
        token.value = authResponse.token
        user.value = authResponse.user
        localStorage.setItem('feedoo_token', authResponse.token)
    }

    const register = async (username: string, password: string) => {
        const res = await api.register(username, password)
        setAuth(res)
    }

    const login = async (username: string, password: string) => {
        const res = await api.login(username, password)
        setAuth(res)
    }

    const logout = () => {
        token.value = null
        user.value = null
        localStorage.removeItem('feedoo_token')
    }

    return {
        token,
        user,
        isLoggedIn,
        register,
        login,
        logout,
    }
})
