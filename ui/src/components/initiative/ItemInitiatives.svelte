<script lang="ts">
  import { untrack } from 'svelte';
  import InitiativeProgress from './InitiativeProgress.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { initiativeHref } from './initiativeScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Initiative } from '../../types/initiative';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads its initiatives again */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  let initiatives = $state<Initiative[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/initiatives`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          initiatives = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.initiativesError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });
</script>

{#if initiatives.length}
  <section class="mt-8" aria-labelledby="item-initiatives" data-testid="item-initiatives">
    <h2 id="item-initiatives" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.initiativesOfItem()}
    </h2>

    <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
      {#each initiatives as initiative (initiative.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="item-initiative">
          <span class="min-w-0 break-words">
            <a
              class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href={initiativeHref(initiative)}
              dir="auto"
            >
              {initiative.title}
            </a>
            <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{initiative.scopeName}</span>
          </span>
          <InitiativeProgress progress={initiative.progress} status={initiative.status} label={initiative.title} />
        </li>
      {/each}
    </ul>
  </section>
{/if}
