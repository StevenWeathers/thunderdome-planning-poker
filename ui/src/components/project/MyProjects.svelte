<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import RoadmapHealthBadge from '../roadmap/RoadmapHealthBadge.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { RoadmapHealth } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the full page lists every project and says when there are none, the dashboard shows a few */
    fullPage?: boolean;
  }

  let { xfetch, notifications, fullPage = false }: Props = $props();

  const pageLimit = $derived(fullPage ? 24 : 6);

  let projects = $state<{ id: string; name: string; projectKey: string; description?: string; health?: RoadmapHealth }[]>([]);
  let count = $state(0);
  let loaded = $state(false);

  function getProjects(offset: number) {
    xfetch(`/api/users/${$user.id}/projects?limit=${pageLimit}&offset=${offset}`)
      .then(res => res.json())
      .then(function (result) {
        projects = offset === 0 ? (result.data ?? []) : [...projects, ...result.data];
        count = result.meta?.count ?? projects.length;
        loaded = true;
      })
      .catch(function () {
        notifications.danger($LL.myProjectsError());
      });
  }

  onMount(() => getProjects(0));
</script>

{#if fullPage || projects.length > 0}
  <section class="mb-8" data-testid="my-projects">
    <div class="mb-4 flex items-center justify-between gap-4">
      <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{$LL.myProjects()}</h2>
      {#if !fullPage && count > projects.length}
        <a class="font-semibold text-blue-600 dark:text-sky-400" href={appRoutes.projects}>
          {$LL.projectViewAll({ count })}
        </a>
      {/if}
    </div>
    {#if loaded && projects.length === 0}
      <p class="text-slate-600 dark:text-slate-400">{$LL.projectNoneYet()}</p>
    {/if}
    <ul class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
      {#each projects as project (project.id)}
        <li>
          <a
            href="{appRoutes.projects}/{project.id}"
            class="flex h-full items-start gap-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900/60 p-4 hover:shadow-md"
          >
            <span class="font-mono text-sm rounded bg-gray-100 dark:bg-gray-800 px-2 py-1 dark:text-white">
              {project.projectKey}
            </span>
            <span class="min-w-0">
              <span class="block break-words font-semibold text-slate-900 dark:text-white">{project.name}</span>
              {#if project.health}
                <RoadmapHealthBadge health={project.health} />
              {/if}
              {#if fullPage && project.description}
                <span class="block break-words text-sm text-slate-600 dark:text-slate-400">{project.description}</span>
              {/if}
            </span>
          </a>
        </li>
      {/each}
    </ul>
    {#if fullPage && projects.length < count}
      <div class="mt-4 text-center">
        <HollowButton onClick={() => getProjects(projects.length)}>{$LL.projectLoadMore()}</HollowButton>
      </div>
    {/if}
  </section>
{/if}
