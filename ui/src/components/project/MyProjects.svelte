<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  // projects the user was added to, which is the only way to find them for people outside the team or organization
  let projects = $state<{ id: string; name: string; projectKey: string }[]>([]);

  onMount(() => {
    xfetch(`/api/users/${$user.id}/projects?limit=100&offset=0`)
      .then(res => res.json())
      .then(function (result) {
        projects = result.data ?? [];
      })
      .catch(function () {
        notifications.danger($LL.myProjectsError());
      });
  });
</script>

{#if projects.length > 0}
  <section class="mb-8" data-testid="my-projects">
    <h2 class="mb-4 text-2xl font-bold text-slate-900 dark:text-white">{$LL.myProjects()}</h2>
    <ul class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
      {#each projects as project (project.id)}
        <li>
          <a
            href="{appRoutes.projects}/{project.id}"
            class="flex items-center gap-3 rounded-xl border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900/60 p-4 hover:shadow-md"
          >
            <span class="font-mono text-sm rounded bg-gray-100 dark:bg-gray-800 px-2 py-1 dark:text-white">
              {project.projectKey}
            </span>
            <span class="min-w-0 break-words font-semibold text-slate-900 dark:text-white">{project.name}</span>
          </a>
        </li>
      {/each}
    </ul>
  </section>
{/if}
