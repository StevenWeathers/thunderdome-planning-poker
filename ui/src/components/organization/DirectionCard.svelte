<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import OverviewCard from './OverviewCard.svelte';
  import ObjectiveProgress from '../objective/ObjectiveProgress.svelte';
  import InitiativeProgress from '../initiative/InitiativeProgress.svelte';
  import { instanceHasFeature, scopeApiPrefix, useScopeFeatures } from '../settings/featureVisibility.svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Initiative, InitiativeStatus } from '../../types/initiative';
  import type { Objective } from '../../types/objective';
  import type { CompanyValue, ShoutoutAudience } from '../../types/shoutout';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  // planned and done initiatives are not under way
  const activeStatuses: InitiativeStatus[] = ['on_track', 'at_risk', 'off_track'];

  let values = $state.raw<CompanyValue[]>([]);
  let objectives = $state.raw<Objective[]>([]);
  let initiatives = $state.raw<Initiative[]>([]);

  const orgPrefix = $derived(scopeApiPrefix({ organizationId }));
  const orgRoute = $derived(`${appRoutes.organization}/${organizationId}`);
  const visible = useScopeFeatures(() => orgPrefix);

  const showValues = $derived(visible('shoutouts') && visible('companyValues') && values.length > 0);
  const showObjectives = $derived(visible('objectives') && objectives.length > 0);
  const showInitiatives = $derived(visible('initiatives') && initiatives.length > 0);

  /** those the organization owns itself, not its departments and teams */
  const owned = <T extends { departmentId?: string; teamId?: string }>(items: T[]) =>
    items.filter(item => !item.departmentId && !item.teamId);

  /** today as YYYY-MM-DD where the person is */
  function today(): string {
    const now = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');

    return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
  }

  function get<T>(url: string): Promise<T> {
    return xfetch(url)
      .then(res => res.json())
      .then(result => result.data);
  }

  onMount(() => {
    const requests: Promise<void>[] = [
      // members get the values with what they can share shoutouts with, the list itself is for admins
      get<ShoutoutAudience[]>('/api/shoutouts/audiences').then(audiences => {
        values = audiences.find(a => a.type === 'organization' && a.id === organizationId)?.values ?? [];
      }),
    ];
    if (instanceHasFeature('objectives')) {
      const date = today();
      requests.push(
        get<Objective[]>(`${orgPrefix}/objectives?periodFrom=${date}&periodTo=${date}`).then(listed => {
          objectives = owned(listed).filter(o => !o.context);
        }),
      );
    }
    if (instanceHasFeature('initiatives')) {
      requests.push(
        get<Initiative[]>(`${orgPrefix}/initiatives`).then(listed => {
          initiatives = owned(listed).filter(i => activeStatuses.includes(i.status));
        }),
      );
    }

    // one failure is told once, and leaves the rest showing
    void Promise.allSettled(requests).then(results => {
      if (results.some(result => result.status === 'rejected')) {
        notifications.danger($LL.organizationDirectionError());
      }
    });
  });
</script>

{#snippet heading(title: string, href: string)}
  <h3 class="mb-2 text-sm font-medium">
    <a {href} class="text-gray-500 dark:text-gray-400 hover:underline">{title}</a>
  </h3>
{/snippet}

{#snippet title(name: string, href: string)}
  <a {href} class="block font-semibold text-blue-600 dark:text-sky-400 hover:underline">{name}</a>
{/snippet}

{#if showValues || showObjectives || showInitiatives}
  <OverviewCard id="organization-direction" title={$LL.organizationDirectionTitle()} class="space-y-6">
    {#if showValues}
      <div>
        {@render heading($LL.companyValues(), `${orgRoute}/shoutouts`)}
        <ul class="flex flex-wrap gap-2">
          {#each values as value (value.id)}
            <li class="rounded-full bg-gray-100 px-3 py-1 text-sm text-gray-800 dark:bg-gray-700 dark:text-gray-200">
              {value.name}
            </li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if showObjectives || showInitiatives}
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {#if showObjectives}
          <div class="min-w-0">
            {@render heading($LL.objectives(), `${orgRoute}/objectives`)}
            <ul class="space-y-3">
              {#each objectives as objective (objective.id)}
                <li>
                  {@render title(objective.title, `${orgRoute}/objectives/${objective.id}`)}
                  <ObjectiveProgress progress={objective.progress} status={objective.status} label={objective.title} />
                </li>
              {/each}
            </ul>
          </div>
        {/if}
        {#if showInitiatives}
          <div class="min-w-0">
            {@render heading($LL.initiatives(), `${orgRoute}/initiatives`)}
            <ul class="space-y-3">
              {#each initiatives as initiative (initiative.id)}
                <li>
                  {@render title(initiative.title, `${orgRoute}/initiatives/${initiative.id}`)}
                  <InitiativeProgress
                    progress={initiative.progress}
                    status={initiative.status}
                    label={initiative.title}
                  />
                </li>
              {/each}
            </ul>
          </div>
        {/if}
      </div>
    {/if}
  </OverviewCard>
{/if}
