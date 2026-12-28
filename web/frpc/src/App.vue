<template>
  <DashboardShell product="Client" :links="links" />
</template>

<script setup lang="ts">
import { Connection, User, Setting } from '@element-plus/icons-vue'
import DashboardShell from '@shared/components/DashboardShell.vue'

const links = [
  { label: 'Proxies', to: '/proxies', icon: Connection },
  { label: 'Visitors', to: '/visitors', icon: User },
  { label: 'Config', to: '/config', icon: Setting },
] as const
</script>
