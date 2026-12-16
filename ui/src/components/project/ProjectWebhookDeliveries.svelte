<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectWebhook, WebhookDelivery } from '../../types/projectwebhook';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId?: string;
    /** the API path of the owner when it isn't a project */
    apiPrefix?: string;
    webhook: ProjectWebhook;
    /** whether sending again is allowed, which a project without a subscription isn't */
    canRedeliver: boolean;
    onClose: () => void;
  }

  let { xfetch, notifications, projectId, apiPrefix, webhook, canRedeliver, onClose }: Props = $props();

  const pageSize = 20;

  let deliveries = $state<WebhookDelivery[]>([]);
  let count = $state(0);
  let loaded = $state(false);

  const base = $derived(`${apiPrefix ?? `/api/projects/${projectId}`}/outbound-webhooks/${webhook.id}`);

  function load(offset = 0) {
    xfetch(`${base}/deliveries?limit=${pageSize}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        deliveries = offset === 0 ? result.data : [...deliveries, ...result.data];
        count = result.meta?.count ?? deliveries.length;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.projectWebhooksDeliveriesError()));
  }

  function redeliver(delivery: WebhookDelivery) {
    xfetch(`${base}/deliveries/${delivery.id}/redeliver`, { method: 'POST' })
      .then(() => {
        notifications.success($LL.projectWebhooksRedelivered());
        load();
      })
      .catch(() => notifications.danger($LL.projectWebhooksRedeliverError()));
  }

  function outcome(delivery: WebhookDelivery): string {
    if (delivery.deliveredAt) {
      return $LL.projectWebhooksDelivered();
    }
    if (delivery.failedAt) {
      return $LL.projectWebhooksFailed();
    }

    return delivery.attempts > 0 ? $LL.projectWebhooksRetrying({ attempts: delivery.attempts }) : $LL.projectWebhooksPending();
  }

  onMount(() => load());
</script>

<Modal closeModal={onClose} widthClasses="md:w-3/4 lg:w-2/3" ariaLabel={$LL.projectWebhooksDeliveries()}>
  <div data-testid="webhook-deliveries">
    <h3 class="mb-1 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.projectWebhooksDeliveries()}
    </h3>
    <p class="mb-4 break-all font-mono text-sm text-gray-600 dark:text-gray-400" dir="ltr">{webhook.url}</p>

    {#if loaded && deliveries.length === 0}
      <p class="text-gray-700 dark:text-gray-300">{$LL.projectWebhooksDeliveriesEmpty()}</p>
    {/if}

    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each deliveries as delivery (delivery.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="webhook-delivery">
          <div class="min-w-0">
            <span class="font-mono text-sm dark:text-white" dir="ltr">{delivery.event}</span>
            <span
              class="ms-2 text-sm font-semibold {delivery.deliveredAt
                ? 'text-green-600 dark:text-lime-300'
                : delivery.failedAt
                  ? 'text-red-600 dark:text-red-400'
                  : 'text-yellow-700 dark:text-yellow-300'}"
              data-testid="webhook-delivery-outcome"
            >
              {outcome(delivery)}
            </span>
            <div class="text-xs text-gray-600 dark:text-gray-400">
              {new Date(delivery.createdAt).toLocaleString()}
              {#if delivery.lastStatus}· HTTP {delivery.lastStatus}{/if}
              {#if !delivery.deliveredAt && delivery.lastError}· {delivery.lastError}{/if}
            </div>
          </div>
          {#if canRedeliver}
            <HollowButton onClick={() => redeliver(delivery)} testid="webhook-redeliver">
              {$LL.projectWebhooksRedeliver()}
            </HollowButton>
          {/if}
        </li>
      {/each}
    </ul>

    {#if deliveries.length < count}
      <div class="mt-4">
        <HollowButton onClick={() => load(deliveries.length)} testid="webhook-deliveries-more">
          {$LL.projectLoadMore()}
        </HollowButton>
      </div>
    {/if}
  </div>
</Modal>
