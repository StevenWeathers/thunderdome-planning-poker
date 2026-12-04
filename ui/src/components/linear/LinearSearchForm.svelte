<script lang="ts">
  import { untrack } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { buildLinearQuery, defaultLinearFilters, type LinearFilters } from './linearQuery';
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

  let filters = $state<LinearFilters>(defaultLinearFilters());
  let teams = $state<IssueContainer[]>([]);
  let teamQuery = $state('');
  // answers for an earlier connection or search are ignored
  let teamRequest = 0;
  let debounce: ReturnType<typeof setTimeout> | undefined;

  const query = $derived(buildLinearQuery(filters));
  const base = () => `/api/users/${$user.id}/connections/${connectionId}`;
  const rememberKey = () => `thunderdome.linearTeam.${connectionId}`;
  // the chosen team is listed even when a search of the teams has left it out
  const listed = $derived(
    filters.team !== '' && !teams.some(r => r.key === filters.team)
      ? [{ key: filters.team, name: filters.team }, ...teams]
      : teams,
  );

  const fail = async (error: unknown) => notifications.danger(await connectionErrorMessage(error, $LL));

  function remembered(): string {
    try {
      return localStorage.getItem(rememberKey()) ?? '';
    } catch {
      return '';
    }
  }

  function remember(team: string) {
    try {
      if (team === '') {
        localStorage.removeItem(rememberKey());
      } else {
        localStorage.setItem(rememberKey(), team);
      }
    } catch {
      // the choice is only a convenience
    }
  }

  function loadTeams() {
    const current = ++teamRequest;
    xfetch(`${base()}/projects?query=${encodeURIComponent(teamQuery)}`)
      .then(res => res.json())
      .then(result => {
        if (current === teamRequest) {
          teams = result.data;
        }
      })
      .catch(fail);
  }

  function searchTeams() {
    clearTimeout(debounce);
    debounce = setTimeout(loadTeams, 300);
  }

  function submit(event: Event) {
    event.preventDefault();
    if (query !== '') {
      onsearch(query);
    }
  }

  // each connection starts afresh, with the team last used with it
  $effect(() => {
    connectionId;
    untrack(() => {
      filters = { ...defaultLinearFilters(), team: remembered() };
      teams = [];
      teamQuery = '';
      loadTeams();
    });
  });
</script>

<form onsubmit={submit} class="space-y-4 mb-4" data-testid="linear-search">
  <div>
    <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-team">
      {$LL.linearSearchTeam()}
    </label>
    <div class="flex flex-col sm:flex-row gap-2">
      <div class="sm:w-1/3">
        <TextInput
          aria-label={$LL.linearSearchTeamSearch()}
          placeholder={$LL.linearSearchTeamSearch()}
          bind:value={teamQuery}
          oninput={searchTeams}
          autocomplete="off"
        />
      </div>
      <div class="flex-1">
        <SelectInput
          id="linear-team"
          bind:value={filters.team}
          onchange={() => remember(filters.team)}
          data-testid="linear-team"
        >
          <option value="">{$LL.linearSearchChooseTeam()}</option>
          {#each listed as team (team.key)}
            <option value={team.key}>{team.name} ({team.key})</option>
          {/each}
        </SelectInput>
      </div>
    </div>
  </div>

  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-state">
        {$LL.jiraSearchStatus()}
      </label>
      <SelectInput id="linear-state" bind:value={filters.state}>
        <option value="open">{$LL.githubSearchStatusOpen()}</option>
        <option value="closed">{$LL.githubSearchStatusClosed()}</option>
        <option value="all">{$LL.jiraSearchStatusAll()}</option>
      </SelectInput>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-assignee">
        {$LL.jiraSearchAssignee()}
      </label>
      <SelectInput id="linear-assignee" bind:value={filters.assignee}>
        <option value="any">{$LL.jiraSearchAssigneeAny()}</option>
        <option value="me">{$LL.jiraSearchAssigneeMe()}</option>
        <option value="none">{$LL.jiraSearchAssigneeNone()}</option>
      </SelectInput>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-sort">
        {$LL.jiraSearchSort()}
      </label>
      <SelectInput id="linear-sort" bind:value={filters.sort}>
        <option value="createdAt">{$LL.jiraSearchSortCreated()}</option>
        <option value="updatedAt">{$LL.jiraSearchSortUpdated()}</option>
      </SelectInput>
    </div>
  </div>

  <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-labels">
        {$LL.githubSearchLabels()}
      </label>
      <TextInput id="linear-labels" bind:value={filters.labels} autocomplete="off" />
      <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">{$LL.githubSearchLabelsHint()}</p>
    </div>
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-project">
        {$LL.linearSearchProject()}
      </label>
      <TextInput id="linear-project" bind:value={filters.project} autocomplete="off" />
    </div>
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="linear-text">
        {$LL.githubSearchText()}
      </label>
      <TextInput id="linear-text" bind:value={filters.text} autocomplete="off" />
    </div>
  </div>

  {#if query === ''}
    <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="linear-query">{$LL.linearSearchPick()}</p>
  {/if}

  <div class="text-end">
    <SolidButton type="submit" disabled={query === ''} testid="linear-search-submit">
      {$LL.jiraImportSearch()}
    </SolidButton>
  </div>
</form>
