<script lang="ts">
  import { onMount } from 'svelte';
  import { formatScore } from '../workitem/scoring';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ScoringModel, WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
  }

  let { xfetch, notifications, projectPrefix, projectId }: Props = $props();

  // as many as the report shows
  const shown = 10;

  let model = $state<ScoringModel | null>(null);
  let items = $state<WorkItem[]>([]);

  onMount(() => {
    xfetch(`${projectPrefix}/scoring`)
      .then(res => res.json())
      .then(async result => {
        const found = result?.data as ScoringModel | undefined;
        // a project that doesn't score its work has nothing to report
        if (!found?.model) {
          return;
        }
        const listed = await xfetch(
          `${projectPrefix}/items?open=true&scored=true&sort=score&order=desc&limit=${shown}`,
        ).then(res => res.json());
        items = listed.data ?? [];
        model = found;
      })
      .catch(() => notifications.danger($LL.reportError()));
  });

  const value = (item: WorkItem, fieldId: string) => {
    const held = item.customFields?.[fieldId];

    return held === undefined || held === null ? '' : String(held);
  };
</script>

{#if model}
  <section
    class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
    aria-labelledby="report-scoring"
    data-testid="report-scoring"
  >
    <h2 id="report-scoring" class="mb-3 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.scoringReportTitle()}
    </h2>
    {#if items.length}
      <div class="overflow-x-auto">
        <table class="w-full text-start text-sm" data-testid="scoring-report-table">
          <thead>
            <tr>
              <th class="py-1 pe-4 text-start">{$LL.workItemTableKey()}</th>
              <th class="py-1 pe-4 text-start">{$LL.workItemTitle()}</th>
              <th class="py-1 pe-4 text-start">{$LL.scoringScore()}</th>
              {#each model.inputs as input (input.fieldId)}
                <th class="py-1 pe-4 text-start">{input.name}</th>
              {/each}
            </tr>
          </thead>
          <tbody>
            {#each items as item (item.id)}
              <tr class="border-t border-gray-200 dark:border-gray-700">
                <td class="py-1 pe-4" dir="ltr">
                  <a
                    class="text-blue-600 hover:underline dark:text-sky-400"
                    href="{appRoutes.projects}/{projectId}/items/{item.id}">{item.itemKey}</a
                  >
                </td>
                <td class="py-1 pe-4">{item.title}</td>
                <td class="py-1 pe-4 font-semibold" dir="ltr">{item.score != null ? formatScore(item.score) : ''}</td>
                {#each model.inputs as input (input.fieldId)}
                  <td class="py-1 pe-4">{value(item, input.fieldId)}</td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else}
      <p class="py-2 text-gray-600 dark:text-gray-400">{$LL.scoringReportEmpty()}</p>
    {/if}
  </section>
{/if}
