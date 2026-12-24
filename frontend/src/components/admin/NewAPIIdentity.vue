<template>
  <div class="mt-1 space-y-0.5 text-xs text-gray-500 dark:text-gray-400">
    <div class="whitespace-nowrap">
      <span class="font-medium text-gray-700 dark:text-gray-200">New API #{{ identity.new_api_user_id }}</span>
      <span v-if="identity.new_api_token_id" class="ml-2">Token #{{ identity.new_api_token_id }}</span>
    </div>
    <button
      v-if="identity.new_api_request_id"
      type="button"
      class="flex max-w-[200px] items-center gap-1 hover:text-primary-600 dark:hover:text-primary-400"
      :aria-label="t('admin.usage.copyNewAPIRequestId')"
      :title="identity.new_api_request_id"
      @click.stop="copyToClipboard(identity.new_api_request_id, t('admin.usage.requestIdCopied'))"
    >
      <span class="truncate font-mono">{{ identity.new_api_request_id }}</span>
      <Icon class="shrink-0" :name="copied ? 'check' : 'copy'" size="sm" />
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useClipboard } from '@/composables/useClipboard'
import type { NewAPIIdentity } from '@/types'

defineProps<{ identity: NewAPIIdentity }>()
const { t } = useI18n()
const { copyToClipboard, copied } = useClipboard()
</script>
