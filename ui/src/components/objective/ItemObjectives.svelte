<script lang="ts">
  import { untrack } from 'svelte';
  import ObjectiveProgress from './ObjectiveProgress.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { objectiveHref } from './objectiveScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Objective } from '../../types/objective';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads its objectives again */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  let objectives = $state<Objective[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/objectives`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          objectives = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.objectivesError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });
</script>

{#if objectives.length}
  <section class="mt-8" aria-labelledby="item-objectives" data-testid="item-objectives">
    <h2 id="item-objectives" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.objectives()}
    </h2>

    <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
      {#each objectives as objective (objective.id)}
        <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="item-objective">
          <span class="min-w-0 break-words">
            <a
              class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href={objectiveHref(objective)}
              dir="auto"
            >
              {objective.title}
            </a>
            <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{objective.scopeName}</span>
          </span>
          <ObjectiveProgress progress={objective.progress} status={objective.status} label={objective.title} />
        </li>
      {/each}
    </ul>
  </section>
{/if}
