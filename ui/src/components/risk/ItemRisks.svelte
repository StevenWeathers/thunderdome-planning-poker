<script lang="ts">
  import { untrack } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { bandClasses, bandLabel, riskPath } from './riskLabels';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Risk } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads its risks again */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  let risks = $state.raw<Risk[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/risks`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          risks = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.risksError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });
</script>

{#if risks.length}
  <section class="mt-8" aria-labelledby="item-risks" data-testid="item-risks">
    <h2 id="item-risks" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.riskItemMitigates()}
    </h2>

    <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
      {#each risks as risk (risk.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="item-risk">
          <span class="min-w-0 break-words">
            <a
              class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href={riskPath(risk)}
              dir="auto"
            >
              {risk.title}
            </a>
            <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{risk.source.name}</span>
            {#if risk.closedAt}
              <span class="ms-2 text-xs uppercase text-gray-500 dark:text-gray-400">{$LL.riskStateClosed()}</span>
            {/if}
          </span>
          <span class="rounded px-2 py-1 text-sm font-semibold {bandClasses[risk.band]}">
            {risk.score} · {bandLabel($LL, risk.band)}
          </span>
        </li>
      {/each}
    </ul>
  </section>
{/if}
