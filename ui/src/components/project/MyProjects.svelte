<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { FolderKanban } from '@lucide/svelte';
  import { appRoutes, AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import RoadmapHealthBadge from '../roadmap/RoadmapHealthBadge.svelte';
  import ProjectKeyTag from '../global/ProjectKeyTag.svelte';
  import { logoSrc } from '../global/entityColor';
  import ProjectFavoriteButton from './ProjectFavoriteButton.svelte';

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

  let projects = $state<{ id: string; name: string; projectKey: string; color?: string; logoVersion?: number; description?: string; health?: RoadmapHealth; isFavorite?: boolean }[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  let favoritesOnly = $state(false);

  // size is how many to read from the start, which a reload keeps at what is already shown
  function getProjects(offset: number, size = pageLimit) {
    xfetch(`/api/users/${$user.id}/projects?limit=${size}&offset=${offset}&favorites=${favoritesOnly}`)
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

  function handleFavoritesOnly(e: Event) {
    favoritesOnly = (e.currentTarget as HTMLInputElement).checked;
    getProjects(0);
  }

  onMount(() => getProjects(0));
</script>

{#if loaded}
  <section class="mb-8" data-testid="my-projects">
    <div class="mb-4 flex items-center justify-between gap-4">
      <h2 class="text-2xl font-bold text-slate-900 dark:text-white">{$LL.myProjects()}</h2>
      {#if !fullPage && count > 0}
        <a class="font-semibold text-blue-600 dark:text-sky-400" href={appRoutes.projects} data-testid="my-projects-link">
          {$LL.projectViewAll({ count })}
        </a>
      {/if}
    </div>
    {#if fullPage}
      <label class="mb-4 flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
        <input
          type="checkbox"
          checked={favoritesOnly}
          onchange={handleFavoritesOnly}
          data-testid="my-projects-favorites-only"
        />
        {$LL.projectFavoritesOnly()}
      </label>
    {/if}
    {#if loaded && projects.length === 0}
      <div
        class="rounded-xl border border-slate-200 bg-white p-8 text-center dark:border-slate-700 dark:bg-slate-900/60"
        data-testid="my-projects-empty"
      >
        <div
          class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-slate-100 dark:bg-slate-800"
        >
          <FolderKanban class="h-8 w-8 text-slate-400" aria-hidden="true" />
        </div>
        <p class="mb-2 text-xl text-slate-600 dark:text-slate-400">{$LL.projectNoneYet()}</p>
        <!-- a filter that hides every favorite doesn't mean they have no projects -->
        {#if !favoritesOnly}
          <p class="mx-auto mb-6 max-w-md text-sm text-slate-500">{$LL.projectNoneYetHint()}</p>
          <SolidButton href={appRoutes.teams} color="blue" testid="my-projects-empty-cta">
            {AppConfig.OrganizationsEnabled ? $LL.orgsAndTeams() : $LL.teams()}
          </SolidButton>
        {/if}
      </div>
    {/if}
    <ul class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
      {#each projects as project (project.id)}
        <li class="relative">
          <a
            href="{appRoutes.projects}/{project.id}"
            class="flex h-full items-start gap-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900/60 p-4 pe-12 hover:shadow-md"
          >
            <ProjectKeyTag
              projectKey={project.projectKey}
              color={project.color}
              logo={logoSrc(`/api/projects/${project.id}`, project.logoVersion)}
              testid="my-project-key"
            />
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
          <!-- beside the link rather than in it, as a button can't be inside one -->
          <div class="absolute end-2 top-2">
            <ProjectFavoriteButton
              {xfetch}
              {notifications}
              projectId={project.id}
              projectName={project.name}
              favorite={project.isFavorite ?? false}
              onChange={() => getProjects(0, Math.max(pageLimit, projects.length))}
            />
          </div>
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
