<script lang="ts">
  import { untrack } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { buildForgejoQuery, defaultForgejoFilters, type ForgejoFilters } from './forgejoQuery';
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

  let filters = $state<ForgejoFilters>(defaultForgejoFilters());
  let repositories = $state<IssueContainer[]>([]);
  let repositoryQuery = $state('');
  // answers for an earlier connection or search are ignored
  let repositoryRequest = 0;
  let debounce: ReturnType<typeof setTimeout> | undefined;

  const query = $derived(buildForgejoQuery(filters));
  const base = () => `/api/users/${$user.id}/connections/${connectionId}`;
  const rememberKey = () => `thunderdome.forgejoRepository.${connectionId}`;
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
      filters = { ...defaultForgejoFilters(), repository: remembered() };
      repositories = [];
      repositoryQuery = '';
      loadRepositories();
    });
  });
</script>

<form onsubmit={submit} class="space-y-4 mb-4" data-testid="forgejo-search">
  <div>
    <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="forgejo-repository">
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
          id="forgejo-repository"
          bind:value={filters.repository}
          onchange={() => remember(filters.repository)}
          data-testid="forgejo-repository"
        >
          <option value="">{$LL.githubSearchChooseRepository()}</option>
          {#each listed as repository (repository.key)}
            <option value={repository.key}>{repository.name}</option>
          {/each}
        </SelectInput>
      </div>
    </div>
  </div>

  <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="forgejo-state">
        {$LL.jiraSearchStatus()}
      </label>
      <SelectInput id="forgejo-state" bind:value={filters.state}>
        <option value="open">{$LL.githubSearchStatusOpen()}</option>
        <option value="closed">{$LL.githubSearchStatusClosed()}</option>
        <option value="all">{$LL.jiraSearchStatusAll()}</option>
      </SelectInput>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="forgejo-assignee">
        {$LL.jiraSearchAssignee()}
      </label>
      <SelectInput id="forgejo-assignee" bind:value={filters.assignee}>
        <option value="any">{$LL.jiraSearchAssigneeAny()}</option>
        <option value="me">{$LL.jiraSearchAssigneeMe()}</option>
      </SelectInput>
    </div>
  </div>

  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="forgejo-labels">
        {$LL.githubSearchLabels()}
      </label>
      <TextInput id="forgejo-labels" bind:value={filters.labels} autocomplete="off" />
      <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.githubSearchLabelsHint()}</p>
    </div>
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="forgejo-milestone">
        {$LL.gitlabSearchMilestone()}
      </label>
      <TextInput id="forgejo-milestone" bind:value={filters.milestone} autocomplete="off" />
    </div>
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="forgejo-text">
        {$LL.githubSearchText()}
      </label>
      <TextInput id="forgejo-text" bind:value={filters.text} autocomplete="off" />
    </div>
  </div>

  {#if query === ''}
    <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="forgejo-query">{$LL.forgejoSearchPick()}</p>
  {/if}

  <div class="text-end">
    <SolidButton type="submit" disabled={query === ''} testid="forgejo-search-submit">
      {$LL.jiraImportSearch()}
    </SolidButton>
  </div>
</form>
