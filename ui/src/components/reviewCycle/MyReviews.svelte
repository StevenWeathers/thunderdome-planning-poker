<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';
  import { formatDay, statusName } from './reviewCycles';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewParticipation, ReviewTask } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let cycles = $state.raw<ReviewParticipation[]>([]);

  const overdue = $derived(
    cycles.flatMap(cycle => cycle.reviews.filter(review => review.overdue).map(review => ({ cycle, review }))),
  );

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

  const card = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
</script>

{#snippet task(review: ReviewTask, closed: boolean, cycleName: string)}
  <li class="flex flex-wrap items-center justify-between gap-2" data-testid="my-review">
    <div class="text-gray-800 dark:text-gray-200">
      <a
        class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
        href="{appRoutes.myReviews}/{review.id}"
      >
        {reviewTypeName($LL, review.type)}: {review.subject.name}
      </a>
      {#if cycleName}<span class="text-sm">· {cycleName}</span>{/if}
    </div>
    <p class="text-sm text-gray-600 dark:text-gray-400">
      {$LL.reviewCycleDueOn({ date: formatDay($locale, review.dueDate) })} · {statusName($LL, review.status)}
      {#if review.overdue}
        <span class="font-semibold text-red-600 dark:text-red-400">· {$LL.reviewOverdueLabel()}</span>
      {:else if closed && review.status !== 'submitted'}
        · {$LL.reviewCycleClosed()}
      {/if}
    </p>
  </li>
{/snippet}

{#if cycles.length}
  <section class="mb-6" aria-labelledby="my-reviews">
    <h2 id="my-reviews" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.reviewsMine()}
    </h2>
    {#if overdue.length}
      <section class="{card} mb-3 border-s-4 border-red-500" aria-labelledby="overdue-reviews">
        <h3 id="overdue-reviews" class="mb-2 font-semibold text-red-700 dark:text-red-400">
          {$LL.reviewsOverdue()}
        </h3>
        <ul class="space-y-2">
          {#each overdue as { cycle, review } (review.id)}
            {@render task(review, cycle.closed, cycle.name)}
          {/each}
        </ul>
      </section>
    {/if}
    <ul class="space-y-3">
      {#each cycles as cycle (cycle.id)}
        <li class={card} data-testid="my-review-cycle">
          <p class="font-semibold break-words text-gray-900 dark:text-white">
            {cycle.name}
            {#if cycle.closed}<span class="text-sm font-normal">· {$LL.reviewCycleClosed()}</span>{/if}
          </p>
          <p class="text-sm text-gray-600 dark:text-gray-300">
            {cycle.organizationName}
            {#if !cycle.project}· {formatDay($locale, cycle.startDate)} – {formatDay($locale, cycle.endDate)}{/if}
          </p>
          {#if !cycle.project}
            <p class="mb-2 text-sm text-gray-600 dark:text-gray-400">
              {cycle.hrReviewers.length
                ? $LL.reviewCyclesMineHR({ names: cycle.hrReviewers.map(r => r.name).join(', ') })
                : $LL.reviewCycleHRNone()}
            </p>
          {/if}
          {#if cycle.peers}
            <p class="mb-2">
              <a
                class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
                href="{appRoutes.reviewPeers}/{cycle.id}"
                aria-label={$LL.reviewPeersOpen({ name: cycle.name })}
              >
                {$LL.reviewPeersTitle()}
              </a>
              {#if cycle.peersToApprove}
                <span class="text-sm font-semibold text-gray-800 dark:text-gray-200">
                  · {$LL.reviewPeersToApprove({ count: cycle.peersToApprove })}
                </span>
              {/if}
            </p>
          {/if}
          <ul class="space-y-2">
            {#each cycle.reviews.filter(review => !review.overdue) as review (review.id)}
              {@render task(review, cycle.closed, '')}
            {/each}
          </ul>
        </li>
      {/each}
    </ul>
  </section>
{/if}
