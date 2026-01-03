<script setup lang="ts">
import { computed } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import BaseLayout from './layouts/BaseLayout.vue'

const route = useRoute()
const isAdminRoute = computed(() => route.path.startsWith('/admin'))
</script>

<template>
  <!-- Admin routes don't use BaseLayout -->
  <component :is="BaseLayout" v-if="!isAdminRoute">
    <RouterView />
  </component>
  <!-- Admin pages render without BaseLayout -->
  <RouterView v-else />
</template>

<style>
#app {
  min-height: 100vh;
}
</style>
