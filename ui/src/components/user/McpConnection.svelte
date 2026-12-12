<script lang="ts">
  import HollowButton from '../global/HollowButton.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';

  interface Props {
    notifications: NotificationService;
  }

  let { notifications }: Props = $props();

  const endpoint = `${window.location.origin}${AppConfig.PathPrefix}/api/mcp`;
  const clientConfig = JSON.stringify(
    { mcpServers: { thunderdome: { type: 'http', url: endpoint, headers: { 'X-API-Key': '<your API key>' } } } },
    null,
    2,
  );

  function copy(text: string) {
    return function () {
      navigator.clipboard
        .writeText(text)
        .then(() => notifications.success($LL.mcpCopied()))
        .catch(() => notifications.danger($LL.mcpCopyFailed()));
    };
  }
</script>

<section data-testid="mcp-connection">
  <h2 class="mb-2 text-2xl md:text-3xl font-semibold font-rajdhani uppercase dark:text-white">
    {$LL.mcpTitle()}
  </h2>
  <p class="mb-2 text-gray-600 dark:text-gray-400">{$LL.mcpDescription()}</p>
  {#if AppConfig.SubscriptionsEnabled}
    <p class="mb-2 text-gray-600 dark:text-gray-400" data-testid="mcp-subscription">
      {$LL.mcpSubscriptionRequired()}
    </p>
  {/if}
  <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.mcpKeyWarning()}</p>

  <div class="mb-4">
    <div class="mb-1 flex flex-wrap items-center gap-2">
      <h3 class="flex-1 font-semibold dark:text-white">{$LL.mcpEndpoint()}</h3>
      <HollowButton onClick={copy(endpoint)} testid="mcp-copy-endpoint">{$LL.mcpCopyEndpoint()}</HollowButton>
    </div>
    <code
      class="block overflow-x-auto rounded bg-gray-100 dark:bg-gray-800 p-3 text-sm dark:text-gray-200"
      dir="ltr"
      data-testid="mcp-endpoint">{endpoint}</code
    >
  </div>

  <div>
    <div class="mb-1 flex flex-wrap items-center gap-2">
      <h3 class="flex-1 font-semibold dark:text-white">{$LL.mcpClientConfig()}</h3>
      <HollowButton onClick={copy(clientConfig)} testid="mcp-copy-config">{$LL.mcpCopyConfig()}</HollowButton>
    </div>
    <pre
      class="overflow-x-auto rounded bg-gray-100 dark:bg-gray-800 p-3 text-sm dark:text-gray-200"
      dir="ltr"
      data-testid="mcp-config">{clientConfig}</pre>
  </div>
</section>
