<template>
  <div class="layout-renderer-container flex flex-col h-full w-full overflow-visible">
    <!-- Unified Standard M3 Studio Workspace (Focus / Studio / Split + Full-Width Docked Video) -->
    <B2StudioView class="flex-1 min-h-0" />
  </div>
</template>

<script setup lang="ts">
import B2StudioView from '../components/studio/B2StudioView.vue';
</script>
