<script lang="ts">
  import { untrack } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { buildGitLabQuery, defaultGitLabFilters, type GitLabFilters } from './gitlabQuery';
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

  let filters = $state<GitLabFilters>(defaultGitLabFilters());
  let projects = $state<IssueContainer[]>([]);
  let projectQuery = $state('');
  // answers for an earlier connection or search are ignored
  let projectRequest = 0;
  let debounce: ReturnType<typeof setTimeout> | undefined;

  const query = $derived(buildGitLabQuery(filters));
  const base = () => `/api/users/${$user.id}/connections/${connectionId}`;
  const rememberKey = () => `thunderdome.gitlabProject.${connectionId}`;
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

  function searchProjects() {
    clearTimeout(debounce);
    debounce = setTimeout(loadProjects, 300);
  }

  function submit(event: Event) {
    event.preventDefault();
    if (query !== '') {
      onsearch(query);
    }
  }

  // each connection starts afresh, with the project last used with it
  $effect(() => {
    connectionId;
    untrack(() => {
      filters = { ...defaultGitLabFilters(), project: remembered() };
      projects = [];
      projectQuery = '';
      loadProjects();
    });
  });
</script>

<form onsubmit={submit} class="space-y-4 mb-4" data-testid="gitlab-search">
  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-scope">
        {$LL.gitlabSearchScope()}
      </label>
      <SelectInput id="gitlab-scope" bind:value={filters.scope}>
        <option value="project">{$LL.gitlabSearchScopeProject()}</option>
        <option value="group">{$LL.gitlabSearchScopeGroup()}</option>
      </SelectInput>
    </div>

    {#if filters.scope === 'project'}
      <div class="sm:col-span-2">
        <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-project">
          {$LL.gitlabSearchProject()}
        </label>
        <div class="flex flex-col sm:flex-row gap-2">
          <div class="sm:w-1/3">
            <TextInput
              aria-label={$LL.gitlabSearchProjectSearch()}
              placeholder={$LL.gitlabSearchProjectSearch()}
              bind:value={projectQuery}
              oninput={searchProjects}
              autocomplete="off"
            />
          </div>
          <div class="flex-1">
            <SelectInput
              id="gitlab-project"
              bind:value={filters.project}
              onchange={() => remember(filters.project)}
              data-testid="gitlab-project"
            >
              <option value="">{$LL.gitlabSearchChooseProject()}</option>
              {#each listed as project (project.key)}
                <option value={project.key}>{project.name}</option>
              {/each}
            </SelectInput>
          </div>
        </div>
      </div>
    {:else}
      <div class="sm:col-span-2">
        <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-group">
          {$LL.gitlabSearchGroup()}
        </label>
        <TextInput id="gitlab-group" bind:value={filters.group} autocomplete="off" />
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.gitlabSearchGroupHint()}</p>
      </div>
    {/if}
  </div>

  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-state">
        {$LL.jiraSearchStatus()}
      </label>
      <SelectInput id="gitlab-state" bind:value={filters.state}>
        <option value="opened">{$LL.githubSearchStatusOpen()}</option>
        <option value="closed">{$LL.githubSearchStatusClosed()}</option>
        <option value="all">{$LL.jiraSearchStatusAll()}</option>
      </SelectInput>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-assignee">
        {$LL.jiraSearchAssignee()}
      </label>
      <SelectInput id="gitlab-assignee" bind:value={filters.assignee}>
        <option value="any">{$LL.jiraSearchAssigneeAny()}</option>
        <option value="me">{$LL.jiraSearchAssigneeMe()}</option>
        <option value="none">{$LL.jiraSearchAssigneeNone()}</option>
      </SelectInput>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-sort">
        {$LL.jiraSearchSort()}
      </label>
      <SelectInput id="gitlab-sort" bind:value={filters.sort}>
        <option value="created_at">{$LL.jiraSearchSortCreated()}</option>
        <option value="updated_at">{$LL.jiraSearchSortUpdated()}</option>
      </SelectInput>
    </div>
  </div>

  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-labels">
        {$LL.githubSearchLabels()}
      </label>
      <TextInput id="gitlab-labels" bind:value={filters.labels} autocomplete="off" />
      <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.githubSearchLabelsHint()}</p>
    </div>
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-milestone">
        {$LL.gitlabSearchMilestone()}
      </label>
      <TextInput id="gitlab-milestone" bind:value={filters.milestone} autocomplete="off" />
    </div>
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="gitlab-text">
        {$LL.githubSearchText()}
      </label>
      <TextInput id="gitlab-text" bind:value={filters.text} autocomplete="off" />
    </div>
  </div>

  {#if query === ''}
    <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="gitlab-query">{$LL.gitlabSearchPick()}</p>
  {/if}

  <div class="text-end">
    <SolidButton type="submit" disabled={query === ''} testid="gitlab-search-submit">
      {$LL.jiraImportSearch()}
    </SolidButton>
  </div>
</form>
