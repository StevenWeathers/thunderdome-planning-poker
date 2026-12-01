<script lang="ts">
  import { untrack } from 'svelte';
  import { SearchIcon } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { buildJql, defaultFilters, parseKeys, type SearchFilters } from './jql';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { IssueContainer, IssueType } from '../../types/integration';

  interface Props {
    connectionId: string;
    /** called with the query to search for */
    onsearch: (jql: string) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { connectionId, onsearch, xfetch, notifications }: Props = $props();

  let filters = $state<SearchFilters>(defaultFilters());
  let projects = $state<IssueContainer[]>([]);
  let projectQuery = $state('');
  let types = $state<IssueType[]>([]);
  // the guided choices write the query, or the person writes it
  let writing = $state(false);
  let custom = $state('');
  // answers for an earlier connection, search or project are ignored
  let projectRequest = 0;
  let typeRequest = 0;
  let debounce: ReturnType<typeof setTimeout> | undefined;

  const generated = $derived(buildJql(filters));
  const jql = $derived(writing ? custom.trim() : generated);
  const base = () => `/api/users/${$user.id}/connections/${connectionId}`;
  const rememberKey = () => `thunderdome.jiraProject.${connectionId}`;
  const keysOnly = $derived(parseKeys(filters.text).length > 0);
  // the chosen project is listed even when a search of the projects has left it out
  const listed = $derived(
    filters.project !== '' && !projects.some(p => p.key === filters.project)
      ? [{ key: filters.project, name: filters.project }, ...projects]
      : projects,
  );

  const fail = async (error: unknown) => notifications.danger(await connectionErrorMessage(error, $LL));

  function remembered(): string {
    try {
      return localStorage.getItem(rememberKey()) ?? '';
    } catch {
      return '';
    }
  }

  function remember(project: string) {
    try {
      if (project === '') {
        localStorage.removeItem(rememberKey());
      } else {
        localStorage.setItem(rememberKey(), project);
      }
    } catch {
      // the choice is only a convenience
    }
  }

  function loadProjects() {
    const current = ++projectRequest;
    xfetch(`${base()}/projects?query=${encodeURIComponent(projectQuery)}`)
      .then(res => res.json())
      .then(result => {
        if (current === projectRequest) {
          projects = result.data;
        }
      })
      .catch(fail);
  }

  function loadTypes() {
    const current = ++typeRequest;
    types = [];
    if (filters.project === '') {
      return;
    }
    xfetch(`${base()}/projects/${encodeURIComponent(filters.project)}/issue-types`)
      .then(res => res.json())
      .then(result => {
        if (current === typeRequest) {
          types = result.data;
        }
      })
      .catch(fail);
  }

  function chooseProject() {
    filters.types = [];
    remember(filters.project);
    loadTypes();
  }

  function searchProjects() {
    clearTimeout(debounce);
    debounce = setTimeout(loadProjects, 300);
  }

  function toggleType(name: string, checked: boolean) {
    filters.types = checked ? [...filters.types, name] : filters.types.filter(t => t !== name);
  }

  function editJql() {
    custom = generated;
    writing = true;
  }

  function submit(event: Event) {
    event.preventDefault();
    if (jql !== '') {
      onsearch(jql);
    }
  }

  // each connection starts afresh, with the project last used with it
  $effect(() => {
    connectionId;
    untrack(() => {
      filters = { ...defaultFilters(), project: remembered() };
      projects = [];
      projectQuery = '';
      writing = false;
      custom = '';
      loadProjects();
      loadTypes();
    });
  });
</script>

<form onsubmit={submit} class="space-y-4 mb-4" data-testid="jira-search">
  {#if !writing}
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="jira-project">
        {$LL.jiraSearchProject()}
      </label>
      <div class="flex flex-col sm:flex-row gap-2">
        <div class="sm:w-1/3">
          <TextInput
            aria-label={$LL.jiraSearchProjectSearch()}
            placeholder={$LL.jiraSearchProjectSearch()}
            bind:value={projectQuery}
            oninput={searchProjects}
            autocomplete="off"
          />
        </div>
        <div class="flex-1">
          <SelectInput
            id="jira-project"
            bind:value={filters.project}
            onchange={chooseProject}
            data-testid="jira-project"
          >
            <option value="">{$LL.jiraSearchAllProjects()}</option>
            {#each listed as project (project.key)}
              <option value={project.key}>{project.name} ({project.key})</option>
            {/each}
          </SelectInput>
        </div>
      </div>
    </div>

    {#if types.length > 0}
      <fieldset>
        <legend class="font-medium text-gray-700 dark:text-gray-300 mb-1">{$LL.jiraSearchTypes()}</legend>
        <div class="flex flex-wrap gap-x-4 gap-y-1">
          {#each types as type (type.id)}
            <label class="flex items-center gap-2 text-sm cursor-pointer text-gray-700 dark:text-gray-300">
              <input
                type="checkbox"
                checked={filters.types.includes(type.name)}
                onchange={event => toggleType(type.name, event.currentTarget.checked)}
              />
              {type.name}
            </label>
          {/each}
        </div>
        {#if filters.types.length === 0}
          <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.jiraSearchTypesAll()}</p>
        {/if}
      </fieldset>
    {/if}

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-2" class:opacity-50={keysOnly}>
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="jira-status">
          {$LL.jiraSearchStatus()}
        </label>
        <SelectInput id="jira-status" bind:value={filters.status} disabled={keysOnly}>
          <option value="open">{$LL.jiraSearchStatusOpen()}</option>
          <option value="all">{$LL.jiraSearchStatusAll()}</option>
          <option value="todo">{$LL.jiraSearchStatusTodo()}</option>
          <option value="inprogress">{$LL.jiraSearchStatusInProgress()}</option>
          <option value="done">{$LL.jiraSearchStatusDone()}</option>
        </SelectInput>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="jira-assignee">
          {$LL.jiraSearchAssignee()}
        </label>
        <SelectInput id="jira-assignee" bind:value={filters.assignee} disabled={keysOnly}>
          <option value="any">{$LL.jiraSearchAssigneeAny()}</option>
          <option value="me">{$LL.jiraSearchAssigneeMe()}</option>
          <option value="none">{$LL.jiraSearchAssigneeNone()}</option>
        </SelectInput>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="jira-sort">
          {$LL.jiraSearchSort()}
        </label>
        <SelectInput id="jira-sort" bind:value={filters.sort} disabled={keysOnly}>
          <option value="created">{$LL.jiraSearchSortCreated()}</option>
          <option value="updated">{$LL.jiraSearchSortUpdated()}</option>
          <option value="priority">{$LL.jiraSearchSortPriority()}</option>
        </SelectInput>
      </div>
    </div>

    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="jira-text">
        {$LL.jiraSearchText()}
      </label>
      <TextInput id="jira-text" bind:value={filters.text} autocomplete="off" />
      <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.jiraSearchTextHint()}</p>
    </div>

    <div class="text-sm">
      <div class="font-medium text-gray-700 dark:text-gray-300">{$LL.jiraSearchJql()}</div>
      <code
        class="block break-words rounded bg-gray-100 dark:bg-gray-900 p-2 text-gray-800 dark:text-gray-200"
        data-testid="jira-jql"
      >
        {generated === '' ? $LL.jiraSearchPick() : generated}
      </code>
      <button
        type="button"
        class="mt-1 text-blue-700 dark:text-sky-400 underline"
        onclick={editJql}
        data-testid="jira-edit-jql"
      >
        {$LL.jiraSearchEditJql()}
      </button>
    </div>
  {:else}
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="jql-search">
        {$LL.jiraSearchJql()}
      </label>
      <div class="relative">
        <div class="absolute inset-y-0 start-0 flex items-center ps-3 pointer-events-none">
          <SearchIcon class="w-4 h-4 text-gray-500 dark:text-gray-400" />
        </div>
        <input
          type="search"
          id="jql-search"
          class="block w-full p-3 ps-10 text-sm text-gray-900 border border-gray-300 rounded-lg bg-gray-50 dark:bg-gray-700 dark:border-gray-600 dark:text-white"
          placeholder={$LL.jiraImportPlaceholder()}
          bind:value={custom}
          required
        />
      </div>
      <button
        type="button"
        class="mt-1 text-sm text-blue-700 dark:text-sky-400 underline"
        onclick={() => (writing = false)}
        data-testid="jira-use-filters"
      >
        {$LL.jiraSearchUseFilters()}
      </button>
    </div>
  {/if}

  <div class="text-end">
    <SolidButton type="submit" disabled={jql === ''} testid="jira-search-submit">
      {$LL.jiraImportSearch()}
    </SolidButton>
  </div>
</form>
