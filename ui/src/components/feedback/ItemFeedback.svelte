<script lang="ts">
  import { untrack } from 'svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FeedbackItemSummary } from '../../types/feedback';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which counts again */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  let summary = $state<FeedbackItemSummary | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/feedback`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          summary = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.feedbackItemError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });
</script>

{#if summary?.posts}
  <section class="mt-8" aria-labelledby="item-feedback" data-testid="item-feedback">
    <h2 id="item-feedback" class="mb-2 font-rajdhani text-2xl font-semibold uppercase dark:text-white">
      {$LL.feedback()}
    </h2>
    <dl class="grid grid-cols-3 gap-4 rounded-lg bg-white p-4 text-center shadow dark:bg-gray-800">
      <div>
        <dd class="text-2xl font-semibold" data-testid="item-feedback-posts">{summary.posts}</dd>
        <dt class="text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackItemPosts()}</dt>
      </div>
      <div>
        <dd class="text-2xl font-semibold" data-testid="item-feedback-votes">{summary.votes}</dd>
        <dt class="text-sm text-gray-600 dark:text-gray-400">{$LL.feedbackItemVotes()}</dt>
      </div>
      <div>
        <dd class="text-2xl font-semibold" data-testid="item-feedback-requesters">{summary.requesters}</dd>
        <dt class="text-sm text-gray-600 dark:text-gray-400">
          {$LL.feedbackItemRequesters()}
        </dt>
      </div>
    </dl>
  </section>
{/if}
