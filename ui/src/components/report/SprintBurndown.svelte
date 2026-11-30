<script lang="ts">
  import { untrack } from 'svelte';
  import BurndownChart from './BurndownChart.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReportUnit, SprintBurndown } from '../../types/report';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    /** a sprint that has started */
    sprint: Sprint;
    unit: ReportUnit;
  }

  let { xfetch, notifications, projectPrefix, sprint, unit }: Props = $props();

  let burndown = $state<SprintBurndown | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  function load(sprintId: string) {
    const request = ++latest;
    burndown = null;
    // the days are the viewer's own
    const offset = -new Date().getTimezoneOffset();

    xfetch(`${projectPrefix}/sprints/${sprintId}/burndown?offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          burndown = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.reportError());
      });
  }

  $effect(() => {
    const id = sprint.id;
    untrack(() => load(id));
  });
</script>

{#if burndown}
  <BurndownChart {burndown} {unit} label={$LL.reportBurndownOf({ name: sprint.name })} />
{:else}
  <div class="min-h-40"></div>
{/if}
