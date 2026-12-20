<script lang="ts">
  import LL, { locale } from '../../../i18n/i18n-svelte';
  import Badge from '../../global/Badge.svelte';
  import Overview from './Overview.svelte';
  import { fetchData } from './fetchData';

  import type { ApiClient } from '../../../types/apiclient';
  import type { PrivateFeedback, PrivateFeedbackRequests } from '../../../types/privateFeedback';

  interface Props {
    xfetch: ApiClient;
  }

  let { xfetch }: Props = $props();

  // listing marks nothing as read
  const load = () =>
    Promise.all([
      fetchData<PrivateFeedback[]>(xfetch, '/api/private-feedback?box=received&limit=3'),
      fetchData<PrivateFeedbackRequests>(xfetch, '/api/private-feedback/requests'),
    ]);
</script>

<Overview {load}>
  {#snippet children([received, requests])}
    {@const waiting = requests.incoming.filter(request => request.canAnswer).length}
    {#if waiting}
      <p class="font-semibold">{$LL.myGrowthRequestsWaiting({ count: waiting })}</p>
    {/if}
    {#if received.length === 0}
      <p>{$LL.myGrowthFeedbackNone()}</p>
    {:else}
      <ul class="space-y-1">
        {#each received as feedback (feedback.id)}
          <li class="flex flex-wrap items-center gap-2">
            <span dir="auto">{feedback.author?.name ?? $LL.shoutoutFormerMember()}</span>
            <time class="text-gray-500 dark:text-gray-400" datetime={feedback.createdDate}>
              {new Date(feedback.createdDate).toLocaleDateString($locale)}
            </time>
            {#if !feedback.read}
              <Badge label={$LL.myGrowthNew()} color="blue" class="!px-2 !py-0 text-xs" />
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  {/snippet}
</Overview>
