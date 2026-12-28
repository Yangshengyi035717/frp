<template>
  <DashboardShell product="Server" :links="links" />
</template>

<script setup lang="ts">
import { Connection, Grid, Monitor } from '@element-plus/icons-vue'
import DashboardShell from '@shared/components/DashboardShell.vue'

const links = [
  { label: 'Overview', to: '/', icon: Grid },
  { label: 'Clients', to: '/clients', icon: Monitor },
  { label: 'Proxies', to: '/proxies', icon: Connection, detailPrefix: '/proxy/' },
] as const
</script>
