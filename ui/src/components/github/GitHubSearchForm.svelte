<script lang="ts">
  import { untrack } from 'svelte';
  import { SearchIcon } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { buildGitHubQuery, defaultGitHubFilters, type GitHubFilters } from './githubQuery';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { IssueContainer } from '../../types/integration';

  interface Props {
    connectionId: string;
    /** called with the search to make */
    onsearch: (query: string) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { connectionId, onsearch, xfetch, notifications }: Props = $props();

  let filters = $state<GitHubFilters>(defaultGitHubFilters());
  let repositories = $state<IssueContainer[]>([]);
  let repositoryQuery = $state('');
  // the guided choices write the search, or the person writes it
  let writing = $state(false);
  let custom = $state('');
  // answers for an earlier connection or search are ignored
  let repositoryRequest = 0;
  let debounce: ReturnType<typeof setTimeout> | undefined;

  const generated = $derived(buildGitHubQuery(filters));
  const query = $derived(writing ? custom.trim() : generated);
  const base = () => `/api/users/${$user.id}/connections/${connectionId}`;
  const rememberKey = () => `thunderdome.githubRepository.${connectionId}`;
  // the chosen repository is listed even when a search of the repositories has left it out
  const listed = $derived(
    filters.repository !== '' && !repositories.some(r => r.key === filters.repository)
      ? [{ key: filters.repository, name: filters.repository }, ...repositories]
      : repositories,
  );

  const fail = async (error: unknown) => notifications.danger(await connectionErrorMessage(error, $LL));

  function remembered(): string {
    try {
      return localStorage.getItem(rememberKey()) ?? '';
    } catch {
      return '';
    }
  }

  function remember(repository: string) {
    try {
      if (repository === '') {
        localStorage.removeItem(rememberKey());
      } else {
        localStorage.setItem(rememberKey(), repository);
      }
    } catch {
      // the choice is only a convenience
    }
  }

  function loadRepositories() {
    const current = ++repositoryRequest;
    xfetch(`${base()}/projects?query=${encodeURIComponent(repositoryQuery)}`)
      .then(res => res.json())
      .then(result => {
        if (current === repositoryRequest) {
          repositories = result.data;
        }
      })
      .catch(fail);
  }

  function searchRepositories() {
    clearTimeout(debounce);
    debounce = setTimeout(loadRepositories, 300);
  }

  function editQuery() {
    custom = generated;
    writing = true;
  }

  function submit(event: Event) {
    event.preventDefault();
    if (query !== '') {
      onsearch(query);
    }
  }

  // each connection starts afresh, with the repository last used with it
  $effect(() => {
    connectionId;
    untrack(() => {
      filters = { ...defaultGitHubFilters(), repository: remembered() };
      repositories = [];
      repositoryQuery = '';
      writing = false;
      custom = '';
      loadRepositories();
    });
  });
</script>

<form onsubmit={submit} class="space-y-4 mb-4" data-testid="github-search">
  {#if !writing}
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-repository">
        {$LL.githubSearchRepository()}
      </label>
      <div class="flex flex-col sm:flex-row gap-2">
        <div class="sm:w-1/3">
          <TextInput
            aria-label={$LL.githubSearchRepositorySearch()}
            placeholder={$LL.githubSearchRepositorySearch()}
            bind:value={repositoryQuery}
            oninput={searchRepositories}
            autocomplete="off"
          />
        </div>
        <div class="flex-1">
          <SelectInput
            id="github-repository"
            bind:value={filters.repository}
            onchange={() => remember(filters.repository)}
            data-testid="github-repository"
          >
            <option value="">{$LL.githubSearchChooseRepository()}</option>
            {#each listed as repository (repository.key)}
              <option value={repository.key}>{repository.name}</option>
            {/each}
          </SelectInput>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-status">
          {$LL.jiraSearchStatus()}
        </label>
        <SelectInput id="github-status" bind:value={filters.status}>
          <option value="open">{$LL.githubSearchStatusOpen()}</option>
          <option value="closed">{$LL.githubSearchStatusClosed()}</option>
          <option value="all">{$LL.jiraSearchStatusAll()}</option>
        </SelectInput>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-assignee">
          {$LL.jiraSearchAssignee()}
        </label>
        <SelectInput id="github-assignee" bind:value={filters.assignee}>
          <option value="any">{$LL.jiraSearchAssigneeAny()}</option>
          <option value="me">{$LL.jiraSearchAssigneeMe()}</option>
          <option value="none">{$LL.jiraSearchAssigneeNone()}</option>
        </SelectInput>
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-sort">
          {$LL.jiraSearchSort()}
        </label>
        <SelectInput id="github-sort" bind:value={filters.sort}>
          <option value="created">{$LL.jiraSearchSortCreated()}</option>
          <option value="updated">{$LL.jiraSearchSortUpdated()}</option>
        </SelectInput>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
      <div>
        <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-labels">
          {$LL.githubSearchLabels()}
        </label>
        <TextInput id="github-labels" bind:value={filters.labels} autocomplete="off" />
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.githubSearchLabelsHint()}</p>
      </div>
      <div>
        <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-text">
          {$LL.githubSearchText()}
        </label>
        <TextInput id="github-text" bind:value={filters.text} autocomplete="off" />
      </div>
    </div>

    <div class="text-sm">
      <div class="font-medium text-gray-700 dark:text-gray-300">{$LL.githubSearchQuery()}</div>
      <code
        class="block break-words rounded bg-gray-100 dark:bg-gray-900 p-2 text-gray-800 dark:text-gray-200"
        data-testid="github-query"
      >
        {generated === '' ? $LL.githubSearchPick() : generated}
      </code>
      <button
        type="button"
        class="mt-1 text-blue-700 dark:text-sky-400 underline"
        onclick={editQuery}
        data-testid="github-edit-query"
      >
        {$LL.githubSearchEditQuery()}
      </button>
    </div>
  {:else}
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="github-query-input">
        {$LL.githubSearchQuery()}
      </label>
      <div class="relative">
        <div class="absolute inset-y-0 start-0 flex items-center ps-3 pointer-events-none">
          <SearchIcon class="w-4 h-4 text-gray-500 dark:text-gray-400" />
        </div>
        <input
          type="search"
          id="github-query-input"
          class="block w-full p-3 ps-10 text-sm text-gray-900 border border-gray-300 rounded-lg bg-gray-50 dark:bg-gray-700 dark:border-gray-600 dark:text-white"
          placeholder={$LL.githubImportPlaceholder()}
          bind:value={custom}
          required
        />
      </div>
      <button
        type="button"
        class="mt-1 text-sm text-blue-700 dark:text-sky-400 underline"
        onclick={() => (writing = false)}
        data-testid="github-use-filters"
      >
        {$LL.jiraSearchUseFilters()}
      </button>
    </div>
  {/if}

  <div class="text-end">
    <SolidButton type="submit" disabled={query === ''} testid="github-search-submit">
      {$LL.jiraImportSearch()}
    </SolidButton>
  </div>
</form>
