<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';
  import { cycleTypes, formatDay } from './reviewCycles';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewParticipation } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let cycles = $state.raw<ReviewParticipation[]>([]);

  onMount(() => {
    xfetch('/api/my-review-cycles')
      .then(res => res.json())
      .then(result => {
        cycles = result.data;
      })
      .catch(() => {
        notifications.danger($LL.reviewCyclesLoadError());
      });
  });
</script>

{#if cycles.length}
  <section class="mb-6" aria-labelledby="my-review-cycles">
    <h2 id="my-review-cycles" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.reviewCyclesMine()}
    </h2>
    <ul class="space-y-3">
      {#each cycles as cycle (cycle.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
          <p class="font-semibold break-words text-gray-900 dark:text-white">{cycle.name}</p>
          <p class="text-sm text-gray-600 dark:text-gray-300">
            {cycle.organizationName} · {formatDay($locale, cycle.startDate)} – {formatDay($locale, cycle.endDate)}
          </p>
          <ul class="text-sm text-gray-800 dark:text-gray-200">
            {#each cycleTypes.filter(type => cycle.dueDates[type]) as type (type)}
              <li>
                {reviewTypeName($LL, type)}: {$LL.reviewCycleDueOn({
                  date: formatDay($locale, cycle.dueDates[type]!),
                })}
              </li>
            {/each}
          </ul>
          <p class="text-sm text-gray-600 dark:text-gray-400">
            {cycle.hrReviewers.length
              ? $LL.reviewCyclesMineHR({ names: cycle.hrReviewers.map(r => r.name).join(', ') })
              : $LL.reviewCycleHRNone()}
          </p>
        </li>
      {/each}
    </ul>
  </section>
{/if}
