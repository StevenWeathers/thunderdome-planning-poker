<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { rememberOrgStructure } from './orgStructure.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let enabled = $state(true);
  let treeAdminsOnly = $state(false);
  let loaded = $state(false);

  function save() {
    const body = { enabled, treeAdminsOnly };

    xfetch(`${apiPrefix}/structure`, { method: 'PUT', body })
      .then(() => {
        rememberOrgStructure(apiPrefix, body.enabled);
        notifications.success($LL.orgStructureSaveSuccess());
      })
      .catch(() => {
        notifications.danger($LL.orgStructureSaveError());
        load();
      });
  }

  function load() {
    xfetch(`${apiPrefix}/structure`)
      .then(res => res.json())
      .then(result => {
        enabled = result.data.enabled;
        treeAdminsOnly = result.data.treeAdminsOnly;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.orgStructureSaveError());
      });
  }

  onMount(load);
</script>

<div class="my-8 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="org-structure-settings">
  <h2 class="mb-1 text-2xl font-semibold font-rajdhani dark:text-white">{$LL.orgStructure()}</h2>
  <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">{$LL.orgStructureHelp()}</p>
  {#if loaded}
    <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
      <input type="checkbox" bind:checked={enabled} onchange={save} class="rounded border-indigo-400" />
      {$LL.orgStructureEnable()}
    </label>
    {#if enabled}
      <label class="mt-2 flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
        <input type="checkbox" bind:checked={treeAdminsOnly} onchange={save} class="rounded border-indigo-400" />
        {$LL.orgStructureTreeAdminsOnly()}
      </label>
    {/if}
  {/if}
</div>
