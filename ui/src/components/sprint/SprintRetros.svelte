<script lang="ts">
  import { onMount } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import AddExistingSession from '../project/AddExistingSession.svelte';
  import ProjectRetroCreate from './ProjectRetroCreate.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: { route: (path: string) => void };
    projectId: string;
    sprintId: string;
    /** whether the user may only look */
    readOnly?: boolean;
  }

  let { xfetch, notifications, router, projectId, sprintId, readOnly = false }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let retros = $state<{ id: string; name: string }[]>([]);
  let loaded = $state(false);
  let creating = $state(false);
  let linking = $state(false);

  function load() {
    xfetch(`${projectPrefix}/retros?sprintId=${sprintId}&limit=100`)
      .then(res => res.json())
      .then(result => {
        retros = result.data;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.teamGetRetrosError()));
  }

  onMount(load);
</script>

<section
  class="mb-6 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
  aria-labelledby="sprint-retros"
  data-testid="sprint-retros"
>
  <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
    <h2 id="sprint-retros" class="font-rajdhani text-xl font-semibold uppercase dark:text-white">{$LL.retros()}</h2>
    {#if !readOnly}
      <div class="flex flex-wrap gap-2">
        <HollowButton onClick={() => (linking = true)} testid="sprint-retro-link">{$LL.sprintRetroLink()}</HollowButton>
        <SolidButton onClick={() => (creating = true)} testid="sprint-retro-start">
          {$LL.sprintRetroStart()}
        </SolidButton>
      </div>
    {/if}
  </div>
  {#if loaded && retros.length === 0}
    <p class="text-gray-600 dark:text-gray-400">{$PL.sprintRetrosNone()}</p>
  {/if}
  <ul class="space-y-1">
    {#each retros as retro (retro.id)}
      <li>
        <a
          class="break-words text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href="{appRoutes.retro}/{retro.id}">{retro.name}</a
        >
      </li>
    {/each}
  </ul>
</section>

{#if creating}
  <ProjectRetroCreate
    {projectId}
    {sprintId}
    toggleClose={() => (creating = false)}
    {xfetch}
    {notifications}
    {router}
  />
{/if}

{#if linking}
  <AddExistingSession
    {xfetch}
    {notifications}
    sessionsEndpoint={`${projectPrefix}/linkable-retros`}
    params={{ withoutSprint: 'true' }}
    linkPrefix={`${projectPrefix}/retros`}
    linkBody={{ sprintId }}
    toggleClose={() => (linking = false)}
    onAdded={() => {
      linking = false;
      load();
    }}
  />
{/if}
