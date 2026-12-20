<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import OverviewCard from './OverviewCard.svelte';
  import ProjectKeyTag from '../global/ProjectKeyTag.svelte';
  import RoadmapHealthBadge from '../roadmap/RoadmapHealthBadge.svelte';
  import { logoSrc } from '../global/entityColor';
  import { instanceHasFeature, scopeApiPrefix, useScopeFeatures } from '../settings/featureVisibility.svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TroubledProject } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  let projects = $state.raw<TroubledProject[]>([]);

  const orgPrefix = $derived(scopeApiPrefix({ organizationId }));
  const visible = useScopeFeatures(() => orgPrefix);

  onMount(() => {
    if (!instanceHasFeature('projects')) {
      return;
    }

    xfetch(`${orgPrefix}/projects-in-trouble`)
      .then(res => res.json())
      .then(result => {
        projects = result.data;
      })
      .catch(() => {
        notifications.danger($LL.organizationDeliveryHealthError());
      });
  });
</script>

{#if visible('projects') && projects.length > 0}
  <OverviewCard id="organization-delivery-health" title={$LL.organizationDeliveryHealthTitle()}>
    <h3 class="mb-2 text-sm font-medium">
      <a
        href="{appRoutes.organization}/{organizationId}/projects"
        class="text-gray-500 dark:text-gray-400 hover:underline">{$LL.projects()}</a
      >
    </h3>
    <ul class="space-y-3">
      {#each projects as project (project.id)}
        <li class="flex flex-wrap items-center gap-2">
          <ProjectKeyTag
            projectKey={project.projectKey}
            color={project.color}
            logo={logoSrc(`/api/projects/${project.id}`, project.logoVersion)}
          />
          <a
            href="{appRoutes.projects}/{project.id}"
            class="min-w-0 break-words font-semibold text-blue-600 dark:text-sky-400 hover:underline">{project.name}</a
          >
          <span class="ms-auto flex items-center gap-2">
            <RoadmapHealthBadge health={project.health} />
            <time datetime={project.healthDate} class="text-sm text-gray-600 dark:text-gray-400">
              {new Date(project.healthDate).toLocaleDateString($locale, { dateStyle: 'medium' })}
            </time>
          </span>
        </li>
      {/each}
    </ul>
  </OverviewCard>
{/if}
