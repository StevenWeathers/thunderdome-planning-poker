<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import ItemPicker from '../workitem/ItemPicker.svelte';
  import { gameMaxItems } from '../workitem/gameItems';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    handleImport: (itemIds: string[]) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { handleImport, xfetch, notifications }: Props = $props();

  let projects = $state<{ id: string; name: string }[]>([]);
  let projectId = $state('');
  let search = $state('');
  let items = $state<WorkItem[]>([]);
  let count = $state(0);
  let selected = $state<string[]>([]);
  let loaded = $state(false);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older answer must not replace a newer one
  let request = 0;

  function getItems() {
    const current = ++request;
    if (!projectId) {
      return;
    }
    const query = new URLSearchParams({ search: search.trim(), limit: String(gameMaxItems) });
    xfetch(`/api/projects/${projectId}/items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          items = result.data;
          count = result.meta.count;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function chooseProject() {
    selected = [];
    items = [];
    loaded = false;
    getItems();
  }

  function handleSearch(event: Event) {
    search = (event.target as HTMLInputElement).value;
    clearTimeout(timer);
    timer = setTimeout(getItems, 250);
  }

  onMount(() => {
    xfetch(`/api/users/${$user.id}/projects?limit=100`)
      .then(res => res.json())
      .then(result => {
        projects = result.data ?? [];
        if (projects.length === 1) {
          projectId = projects[0].id;
          chooseProject();
        }
      })
      .catch(() => {
        notifications.danger($LL.myProjectsError());
      });
  });
  onDestroy(() => clearTimeout(timer));

  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
</script>

<div class="space-y-3">
  <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.gameItemsNotice()}</p>
  <div>
    <label class={labelClass} for="importProject">{$LL.project()}</label>
    <SelectInput bind:value={projectId} onchange={chooseProject} id="importProject" name="importProject">
      <option value="" disabled>{$LL.selectProject()}</option>
      {#each projects as project (project.id)}
        <option value={project.id}>{project.name}</option>
      {/each}
    </SelectInput>
  </div>
  {#if projectId}
    <div>
      <label class={labelClass} for="importItemSearch">{$LL.workItemLinkSearch()}</label>
      <TextInput id="importItemSearch" value={search} oninput={handleSearch} autocomplete="off" />
    </div>
    {#if items.length}
      <ItemPicker {items} {selected} max={gameMaxItems} onChange={ids => (selected = ids)} />
      {#if count > items.length}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.workItemLinkMore()}</p>
      {/if}
    {:else if loaded}
      <p class="text-gray-600 dark:text-gray-400" role="status">{$LL.workItemsNoneMatch()}</p>
    {/if}
    <div class="flex justify-end">
      <SolidButton disabled={selected.length === 0} onClick={() => handleImport(selected)} testid="import-work-items">
        {$LL.importSelectedWorkItems({ count: selected.length })}
      </SolidButton>
    </div>
  {/if}
</div>
