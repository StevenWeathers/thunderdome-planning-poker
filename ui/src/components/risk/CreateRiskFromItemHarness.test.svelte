<script lang="ts">
  import CreateRiskFromItem from './CreateRiskFromItem.svelte';
  import { provideRiskCapture } from './riskCapture';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    itemId: string;
    title: string;
  }

  let { xfetch, notifications, itemId, title }: Props = $props();

  // svelte-ignore state_referenced_locally
  provideRiskCapture('retro', () => 's1', xfetch, () => notifications);
</script>

<CreateRiskFromItem {itemId} {title} />
