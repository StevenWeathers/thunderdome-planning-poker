<script module lang="ts">
  import type { Component } from 'svelte';
  import type { IconProps } from '@lucide/svelte';

  export type MetricItem = {
    key: string;
    name: string;
    value: number;
    icon: Component<IconProps>;
  };
</script>

<script lang="ts">
  interface Props {
    metrics: MetricItem[];
  }

  let { metrics }: Props = $props();
</script>

<div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
  {#each metrics as { key, name, value, icon }}
    {@const Icon = icon}
    <div class="bg-white dark:bg-gray-700 rounded-lg shadow-sm p-4 flex items-center">
      <div class="me-4">
        <Icon class="w-8 h-8 text-blue-500 dark:text-blue-400" />
      </div>
      <div>
        <p class="text-sm font-medium text-gray-500 dark:text-gray-400">
          {name}
        </p>
        <p class="text-lg font-semibold text-gray-800 dark:text-white">
          {value}
        </p>
      </div>
    </div>
  {/each}
</div>
