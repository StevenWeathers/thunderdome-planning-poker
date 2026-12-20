<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewResultCycle } from '../../types/reviewCycle';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let cycles = $state.raw<ReviewResultCycle[]>([]);

  const waiting = $derived(
    cycles.flatMap(cycle => cycle.people.filter(person => person.canShare).map(person => ({ cycle, person }))),
  );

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

{#if waiting.length}
  <section class="mb-6" aria-labelledby="results-to-share">
    <h2 id="results-to-share" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.reviewResultsToShareTitle()}
    </h2>
    <ul class="space-y-2 rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      {#each waiting as { cycle, person } (`${cycle.id}/${person.id}`)}
        <li class="flex flex-wrap items-center gap-2" data-testid="result-to-share">
          <a
            class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.reviewResults}/{cycle.id}/{person.id}"
          >
            {person.name}
          </a>
          <span class="text-sm text-gray-600 dark:text-gray-400">· {cycle.name} · {cycle.organizationName}</span>
        </li>
      {/each}
    </ul>
  </section>
{/if}
