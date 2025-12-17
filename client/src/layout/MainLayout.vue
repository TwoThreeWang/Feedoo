<script setup lang="ts">
import AppSidebar from '../components/AppSidebar.vue'
import ArticleList from '../components/ArticleList.vue'
import ArticleReader from '../components/ArticleReader.vue'
</script>

<template>
  <div class="main-layout">
    <AppSidebar class="area-sidebar" />
    <ArticleList class="area-list" />
    <ArticleReader class="area-reader" />
  </div>
</template>

<style scoped>
.main-layout {
  display: grid;
  grid-template-columns: var(--sidebar-width) var(--list-width) 1fr;
  height: 100vh;
  overflow: hidden;
}

@media (max-width: 768px) {
  .main-layout {
    grid-template-columns: 1fr;
  }
  .area-list, .area-reader {
    display: none; /* Logic need to handle mobile view state */
  }
}
</style>
