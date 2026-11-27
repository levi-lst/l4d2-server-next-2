<script setup lang="ts">
  import { onBeforeUnmount, ref } from 'vue';
  import { DownloadOutlined } from '@ant-design/icons-vue';
  import { message } from 'ant-design-vue';
  import { api } from '../services/api';

  const props = defineProps<{ name: string; disabled?: boolean }>();
  const loading = ref(false);
  let controller: AbortController | undefined;

  const download = async () => {
    if (loading.value || props.disabled) return;
    loading.value = true;
    const request = new AbortController();
    controller = request;
    try {
      await api.downloadMap(props.name, request.signal);
    } catch (error) {
      if (!request.signal.aborted) {
        message.error(`下载地图失败：${error instanceof Error ? error.message : String(error)}`);
      }
    } finally {
      loading.value = false;
      controller = undefined;
    }
  };

  onBeforeUnmount(() => controller?.abort());
</script>

<template>
  <a-button
    size="small"
    type="text"
    :loading="loading"
    :disabled="disabled || loading"
    class="!flex !items-center !justify-center"
    title="下载 VPK 到本机"
    :aria-label="`下载 ${name}`"
    @click="download"
  >
    <template #icon><DownloadOutlined /></template>
    <span class="hidden sm:inline">下载</span>
  </a-button>
</template>
