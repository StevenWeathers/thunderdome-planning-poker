<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ItemPicker from '../workitem/ItemPicker.svelte';
  import { gameMaxItems } from '../workitem/gameItems';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** titles typed by hand, one a line */
    typed: string;
    selected: string[];
    /** whether work items can be picked */
    workItems?: boolean;
  }

  let { xfetch, notifications, typed = $bindable(), selected = $bindable(), workItems = true }: Props = $props();

  let projects = $state<{ id: string; name: string }[]>([]);
  let projectId = $state('');
  let search = $state('');
  let items = $state<WorkItem[]>([]);
  let loaded = $state(false);

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older answer must not replace a newer one
  let request = 0;

  function getItems() {
    const current = ++request;
    const query = new URLSearchParams({ search: search.trim(), limit: String(gameMaxItems) });
    xfetch(`/api/projects/${projectId}/items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          items = result.data;
          loaded = true;
        }
      })
      .catch(() => notifications.danger($LL.workItemsError()));
  }

  function chooseProject() {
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
    if (!workItems) {
      return;
    }
    xfetch(`/api/users/${$user.id}/projects?limit=100`)
      .then(res => res.json())
      .then(result => {
        projects = result.data ?? [];
      })
      .catch(() => notifications.danger($LL.myProjectsError()));
  });
  onDestroy(() => clearTimeout(timer));

  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
</script>

<div class="space-y-3">
  <div>
    <label class={labelClass} for="sprintReviewTypedItems">{$LL.sprintReviewTypedItems()}</label>
    <textarea
      id="sprintReviewTypedItems"
      rows="3"
      bind:value={typed}
      class="w-full rounded border-2 border-gray-300 bg-white p-2 text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-200"
    ></textarea>
  </div>

  {#if projects.length}
    <div>
      <label class={labelClass} for="sprintReviewItemProject">{$LL.sprintReviewWorkItems()}</label>
      <SelectInput
        bind:value={projectId}
        onchange={chooseProject}
        id="sprintReviewItemProject"
        name="sprintReviewItemProject"
      >
        <option value="" disabled>{$LL.selectProject()}</option>
        {#each projects as project (project.id)}
          <option value={project.id}>{project.name}</option>
        {/each}
      </SelectInput>
    </div>
  {/if}
  {#if projectId}
    <div>
      <label class={labelClass} for="sprintReviewItemSearch">{$LL.workItemLinkSearch()}</label>
      <TextInput id="sprintReviewItemSearch" value={search} oninput={handleSearch} autocomplete="off" />
    </div>
    {#if items.length}
      <ItemPicker {items} {selected} max={gameMaxItems} onChange={ids => (selected = ids)} />
    {:else if loaded}
      <p class="text-gray-600 dark:text-gray-400" role="status">{$LL.workItemsNoneMatch()}</p>
    {/if}
  {/if}
</div>
