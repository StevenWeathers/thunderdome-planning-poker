<script lang="ts">
  import { onMount } from 'svelte';
  import Badge from '../global/Badge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { lifecycleColor, lifecycleKey, linkKindKey } from './catalogLabels';
  import { catalogServiceHref } from './catalogScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { CatalogService } from '../../types/catalog';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, notifications, projectId }: Props = $props();

  let services = $state<CatalogService[]>([]);
  let ready = $state(false);

  onMount(() => {
    xfetch(`/api/projects/${projectId}/services`)
      .then(res => res.json())
      .then(result => {
        services = result.data;
        ready = true;
      })
      .catch(() => notifications.danger($LL.servicesError()));
  });
</script>

<div class="text-gray-800 dark:text-gray-200">
  {#if ready && services.length === 0}
    <p class="py-8 text-center text-gray-600 dark:text-gray-400" data-testid="project-services-none">
      {$LL.projectServicesNone()}
    </p>
  {:else}
    <ul class="space-y-3">
      {#each services as service (service.id)}
        <li class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="project-service-row">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <a
              class="break-words text-lg font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href={catalogServiceHref(service)}
            >
              {service.name}
            </a>
            <span class="flex items-center gap-2 text-sm text-gray-600 dark:text-gray-400">
              <Badge
                label={$LL[lifecycleKey(service.lifecycle)]()}
                color={lifecycleColor(service.lifecycle)}
                class="!px-2 !py-0.5 text-xs"
              />
              {service.ownerTeamName || $LL.serviceNoOwner()}
            </span>
          </div>
          {#if service.description}
            <p class="mt-1 whitespace-pre-line break-words text-sm text-gray-600 dark:text-gray-400">
              {service.description}
            </p>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>
