<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewRatings } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    cycleId: string;
  }

  let { xfetch, notifications, cycleId }: Props = $props();

  let ratings = $state.raw<ReviewRatings | null>(null);
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const share = (count: number, counts: number[]) => (count / Math.max(1, ...counts)) * 100;

  onMount(() => {
    xfetch(`/api/my-review-results/${cycleId}/ratings`)
      .then(res => res.json())
      .then(result => {
        ratings = result.data;
      })
      .catch(() => notifications.danger($LL.reviewRatingsLoadError()));
  });
</script>

{#if ratings}
  <div class="mt-3 border-t border-gray-200 pt-3 dark:border-gray-700">
    <p class={muted}>{$LL.reviewRatingsAbout({ minimum: ratings.minimum })}</p>
    {#each ratings.groups as group (`${group.questionId} ${group.type}`)}
      <div class="mt-3" data-testid="review-rating-group">
        <h4 class="font-semibold break-words text-gray-900 dark:text-white">
          {group.heading} · {reviewTypeName($LL, group.type)}
        </h4>
        {#if group.withheld}
          <p class={muted}>{$LL.reviewRatingsWithheld({ minimum: ratings.minimum })}</p>
        {:else}
          <p class={muted}>{$LL.reviewRatingsPeople({ count: group.people })}</p>
          <ul class="mt-1 space-y-1">
            {#each group.labels as label, i (i)}
              <li class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] items-center gap-2 text-sm">
                <span class="break-words text-gray-800 dark:text-gray-200">{label}</span>
                <span class="h-2 rounded bg-gray-200 dark:bg-gray-700" aria-hidden="true">
                  <span class="block h-2 rounded bg-indigo-500" style="width: {share(group.counts[i], group.counts)}%"
                  ></span>
                </span>
                <span class="min-w-6 text-end text-gray-800 dark:text-gray-200">{group.counts[i]}</span>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {:else}
      <p class={muted}>{$LL.reviewRatingsNone()}</p>
    {/each}
  </div>
{/if}
