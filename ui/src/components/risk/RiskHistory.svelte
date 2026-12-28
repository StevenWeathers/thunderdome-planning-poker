<script lang="ts">
  import { TrendingDown, TrendingUp } from '@lucide/svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { bandClasses, impactLabel, likelihoodLabel } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskRating } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the risk, where it is registered */
    prefix: string;
    /** read again as the risk changes */
    updatedAt: string;
  }

  let { xfetch, notifications, prefix, updatedAt }: Props = $props();

  let ratings = $state.raw<RiskRating[]>([]);
  const change = $derived(ratings.length > 1 ? ratings[0].score - ratings[1].score : null);

  $effect(() => {
    updatedAt;
    xfetch(`${prefix}/history`)
      .then(res => res.json())
      .then(result => {
        ratings = Array.isArray(result.data) ? result.data : [];
      })
      .catch(() => notifications.danger($LL.risksError()));
  });
</script>

{#if ratings.length > 0}
  <section data-testid="risk-history">
    <h3 class="mb-1 text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.riskHistory()}</h3>
    {#if change !== null}
      <p class="mb-2 flex items-center gap-1 text-sm font-semibold" data-testid="risk-trend">
        {#if change > 0}
          <TrendingUp class="h-4 w-4 text-red-700 dark:text-red-400" aria-hidden="true" />
          {$LL.riskTrendUp({ score: ratings[1].score })}
        {:else if change < 0}
          <TrendingDown class="h-4 w-4 text-green-700 dark:text-green-400" aria-hidden="true" />
          {$LL.riskTrendDown({ score: ratings[1].score })}
        {:else}
          {$LL.riskTrendSame()}
        {/if}
      </p>
    {/if}
    <ul class="max-h-40 space-y-1 overflow-y-auto text-sm">
      {#each ratings as rating, i (i)}
        <li class="flex flex-wrap items-center gap-2" data-testid="risk-rating">
          <span class="rounded px-2 py-0.5 font-semibold {bandClasses[rating.band]}">{rating.score}</span>
          <span>{likelihoodLabel($LL, rating.likelihood)} / {impactLabel($LL, rating.impact)}</span>
          <span class="text-gray-500 dark:text-gray-400">
            <time datetime={rating.createdAt}>{new Date(rating.createdAt).toLocaleDateString($locale)}</time>
            {#if rating.userName}· <bdi>{rating.userName}</bdi>{/if}
          </span>
        </li>
      {/each}
    </ul>
  </section>
{/if}
