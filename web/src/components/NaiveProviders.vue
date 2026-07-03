<template>
  <n-message-provider>
    <n-dialog-provider>
      <n-notification-provider>
        <n-loading-bar-provider>
          <MessageBridge />
          <router-view />
        </n-loading-bar-provider>
      </n-notification-provider>
    </n-dialog-provider>
  </n-message-provider>
</template>

<script setup lang="ts">
import { NMessageProvider, NDialogProvider, NNotificationProvider, NLoadingBarProvider, useMessage, useDialog } from 'naive-ui'
import { defineComponent } from 'vue'

const MessageBridge = defineComponent({
  name: 'MessageBridge',
  setup() {
    window.$message = useMessage()
    window.$dialog = useDialog()
    return () => null
  },
})
</script>
