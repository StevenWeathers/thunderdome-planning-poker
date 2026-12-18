<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewResultCycle, ReviewResultRow } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let cycles = $state.raw<ReviewResultCycle[]>([]);

  const standing = (row: ReviewResultRow) => {
    if (row.canShare) return $LL.reviewResultsToShare();
    if (row.acknowledged) return $LL.reviewResultsAcknowledged();

    return row.shared ? $LL.reviewResultsShared() : $LL.reviewResultsNotShared();
  };

  onMount(() => {
    xfetch('/api/my-review-results')
      .then(res => res.json())
      .then(result => {
        cycles = result.data;
      })
      .catch(() => {
        notifications.danger($LL.reviewResultsLoadError());
      });
  });
</script>

{#if cycles.length}
  <section class="mb-6" aria-labelledby="my-review-results">
    <h2 id="my-review-results" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.reviewResultsTitle()}
    </h2>
    <ul class="space-y-3">
      {#each cycles as cycle (cycle.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="review-result-cycle">
          <p class="mb-2 font-semibold break-words text-gray-900 dark:text-white">
            {cycle.name} <span class="text-sm font-normal">· {cycle.organizationName}</span>
          </p>
          <ul class="space-y-1">
            {#each cycle.people as person (person.id)}
              <li class="flex flex-wrap items-center justify-between gap-2" data-testid="review-result-person">
                <a
                  class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
                  href="{appRoutes.reviewResults}/{cycle.id}/{person.id}"
                >
                  {person.own ? $LL.reviewResultsOwn() : person.name}
                </a>
                <span class="text-sm text-gray-600 dark:text-gray-400">{standing(person)}</span>
              </li>
            {/each}
          </ul>
        </li>
      {/each}
    </ul>
  </section>
{/if}
