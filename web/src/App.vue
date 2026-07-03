<template>
  <n-config-provider :locale="zhCN" :date-locale="dateZhCN">
    <NaiveProviders />
  </n-config-provider>
</template>

<script setup lang="ts">
import { NConfigProvider } from 'naive-ui'
import { zhCN, dateZhCN } from 'naive-ui'
import NaiveProviders from './components/NaiveProviders.vue'
</script>
