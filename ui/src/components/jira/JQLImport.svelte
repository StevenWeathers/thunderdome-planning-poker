<script lang="ts">
  import { onMount } from 'svelte';
  import { SearchIcon } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import FeatureSubscribeBanner from '../global/FeatureSubscribeBanner.svelte';
  import { connectionErrorMessage } from '../integration/connectionErrors';
  import { AppConfig, appRoutes } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Connection, ExternalIssue } from '../../types/integration';

  interface Props {
    /** takes the chosen issues, resolving once they have been accepted */
    handleImport: (connectionId: string, issues: ExternalIssue[]) => Promise<void>;
    onConnectionSelected?: () => void;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { handleImport, onConnectionSelected = () => {}, notifications, xfetch }: Props = $props();

  let connections = $state<Connection[]>([]);
  let loaded = $state(false);
  let selected = $state('');
  let searchJQL = $state('');
  let jqlError = $state('');
  let issues = $state<ExternalIssue[]>([]);
  let importedKeys = $state<string[]>([]);
  let importing = $state(false);
  let searchCompleted = $state(false);
  let loadingMore = $state(false);
  let nextCursor = $state('');
  // later pages must use the query that was searched, not what has since been typed
  let searchedJQL = '';
  // an answer for an earlier search or connection must not be shown
  let request = 0;

  const isGuest = $derived($user.rank === 'GUEST');
  const canUse = $derived(!isGuest && (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)));
  const remaining = $derived(issues.filter(issue => !importedKeys.includes(issue.key)));

  const path = () => `/api/users/${$user.id}/connections`;

  function loadConnections() {
    xfetch(path())
      .then(res => res.json())
      .then(result => {
        connections = (result.data as Connection[]).filter(c => c.provider.startsWith('jira_'));
        loaded = true;
      })
      .catch(async error => notifications.danger(await connectionErrorMessage(error, $LL)));
  }

  function resetResults() {
    request++;
    issues = [];
    importedKeys = [];
    jqlError = '';
    searchCompleted = false;
    loadingMore = false;
    nextCursor = '';
  }

  function handleSearch(event: Event) {
    event.preventDefault();
    resetResults();
    searchedJQL = searchJQL;
    getIssues('');
  }

  function loadMore() {
    loadingMore = true;
    jqlError = '';
    getIssues(nextCursor);
  }

  function getIssues(cursor: string) {
    const current = ++request;

    xfetch(`${path()}/${selected}/search`, { body: { query: searchedJQL, cursor } })
      .then(res => res.json())
      .then(result => {
        if (current !== request) {
          return;
        }
        const keys = new Set(issues.map(issue => issue.key));
        issues = [...issues, ...(result.data.issues as ExternalIssue[]).filter(issue => !keys.has(issue.key))];
        nextCursor = result.data.nextCursor;
        searchCompleted = true;
        loadingMore = false;
      })
      .catch(async error => {
        const message = await connectionErrorMessage(error, $LL);
        if (current !== request) {
          return;
        }
        jqlError = message;
        searchCompleted = true;
        loadingMore = false;
        // a rejected token changes the connection's status
        loadConnections();
      });
  }

  function importChosen(chosen: ExternalIssue[]) {
    importing = true;
    jqlError = '';
    handleImport(selected, chosen)
      .then(() => {
        importedKeys = [...importedKeys, ...chosen.map(issue => issue.key)];
      })
      .catch(async error => {
        jqlError = await connectionErrorMessage(error, $LL);
      })
      .finally(() => {
        importing = false;
      });
  }

  onMount(() => {
    if (canUse) {
      loadConnections();
    }
  });
</script>

{#if isGuest}
  <p class="info-banner">{$LL.connectionsLoginRequired()}</p>
{:else if !canUse}
  <FeatureSubscribeBanner salesPitch={$LL.connectionsSubscribePitch()} />
{:else if loaded && connections.length === 0}
  <p class="info-banner">
    {$LL.jiraImportNoConnection()}
    <a href={appRoutes.profile} class="info-banner-link" target="_blank">{$LL.jiraImportProfileLink()}</a>
  </p>
{:else if loaded}
  <div class="select-wrapper">
    <SelectInput
      id="jira-connection"
      aria-label={$LL.jiraImportSelect()}
      bind:value={selected}
      onchange={() => {
        resetResults();
        onConnectionSelected();
      }}
    >
      <option value="" disabled>{$LL.jiraImportSelect()}</option>
      {#each connections as connection (connection.id)}
        <option value={connection.id} disabled={connection.status === 'reconnect'}>
          {connection.name}{connection.status === 'reconnect' ? ` (${$LL.connectionStatusReconnect()})` : ''}
        </option>
      {/each}
    </SelectInput>
  </div>

  {#if selected !== ''}
    <form onsubmit={handleSearch} class="search-form">
      <label for="jql-search" class="search-label">{$LL.jiraImportSearch()}</label>
      <div class="search-container">
        <div class="search-icon-wrapper">
          <SearchIcon class="w-4 h-4 text-gray-500 dark:text-gray-400" />
        </div>
        <input
          type="search"
          id="jql-search"
          class="search-input"
          placeholder={$LL.jiraImportPlaceholder()}
          bind:value={searchJQL}
          required
        />
        <button type="submit" class="search-button">{$LL.jiraImportSearch()}</button>
      </div>
    </form>

    <div class="stories-wrapper">
      {#if searchCompleted && issues.length === 0 && jqlError === ''}
        <p class="no-stories-message">{$LL.jiraImportNoResults()}</p>
      {/if}
      {#if issues.length > 0 && remaining.length === 0 && nextCursor === ''}
        <p class="all-imported-message">{$LL.jiraImportAllImported()}</p>
      {/if}
      {#if remaining.length > 0}
        <div class="search-result-header">
          <span class="text-lg font-semibold">{$LL.jiraImportResults({ count: remaining.length })}</span>
          <SolidButton onClick={() => importChosen(remaining)} disabled={importing} testid="jira-import-all">
            {$LL.jiraImportAll()}
          </SolidButton>
        </div>
      {/if}
      {#each remaining as issue (issue.key)}
        <div class="story-item" data-testid="jira-issue">
          <div>[{issue.key}] {issue.title}</div>
          <div>
            <SolidButton onClick={() => importChosen([issue])} disabled={importing} testid="jira-import">
              {$LL.jiraImportOne()}
            </SolidButton>
          </div>
        </div>
      {/each}
      <!-- below the results so that a failure to load more is seen -->
      {#if jqlError !== ''}
        <div class="error-message" role="alert">{jqlError}</div>
      {/if}
      {#if nextCursor !== ''}
        <div class="load-more">
          <SolidButton onClick={loadMore} disabled={loadingMore} testid="jira-load-more">
            {$LL.jiraLoadMore()}
          </SolidButton>
        </div>
      {/if}
    </div>
  {/if}
{/if}

<style lang="postcss">
  .info-banner {
    @apply bg-yellow-thunder text-gray-900 p-4 rounded font-bold;
  }

  :root.dark .info-banner {
    @apply bg-yellow-600 text-white;
  }

  .info-banner-link {
    @apply underline;
  }

  .select-wrapper {
    @apply mb-4;
  }

  .search-form {
    @apply mb-4;
  }

  .search-label {
    @apply mb-2 text-sm font-medium text-gray-900 sr-only;
  }

  :root.dark .search-label {
    @apply text-white;
  }

  .search-container {
    @apply relative;
  }

  .search-icon-wrapper {
    @apply absolute inset-y-0 start-0 flex items-center ps-3 pointer-events-none;
  }

  :root.dark .search-icon-wrapper {
    @apply text-gray-400;
  }

  .search-input {
    @apply block w-full p-4 ps-10 text-sm text-gray-900 border border-gray-300 rounded-lg bg-gray-50;
  }

  :root.dark .search-input {
    @apply bg-gray-700 border-gray-600 placeholder-gray-400 text-white;
  }

  .search-input:focus {
    @apply ring-blue-500 border-blue-500;
  }

  :root.dark .search-input:focus {
    @apply ring-blue-500 border-blue-500;
  }

  .search-button {
    @apply text-white absolute end-2.5 bottom-2.5 bg-blue-700 font-medium rounded-lg text-sm px-4 py-2;
  }

  :root.dark .search-button {
    @apply bg-blue-600;
  }

  .search-button:hover {
    @apply bg-blue-800;
  }

  :root.dark .search-button:hover {
    @apply bg-blue-700;
  }

  .search-button:focus {
    @apply ring-4 outline-none ring-blue-300;
  }

  :root.dark .search-button:focus {
    @apply ring-blue-800;
  }

  .search-result-header {
    @apply flex justify-between items-center mb-4 text-gray-700 w-full;
  }

  :root.dark .search-result-header {
    @apply text-gray-300;
  }

  .stories-wrapper {
    @apply flex flex-wrap;
  }

  .error-message {
    @apply p-4 bg-red-50 border-red-500 text-red-800 font-semibold rounded-lg w-full;
  }

  :root.dark .error-message {
    @apply bg-red-900 border-red-700 text-red-200;
  }

  .no-stories-message {
    @apply p-4 text-gray-700 text-center italic w-full rounded-lg bg-gray-200;
  }

  :root.dark .no-stories-message {
    @apply text-gray-200 bg-gray-700;
  }

  .all-imported-message {
    @apply p-4 text-green-700 text-center font-semibold bg-green-50 rounded-lg w-full;
  }

  :root.dark .all-imported-message {
    @apply text-green-200 bg-green-900;
  }

  .load-more {
    @apply flex justify-center w-full mt-2;
  }

  .story-item {
    padding: 0.5rem;
    width: 100%;
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    background-color: theme('colors.gray.200');
    border-radius: 0.5rem;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
    align-items: center;
    margin-bottom: 0.5rem;
  }

  :root.dark .story-item {
    background-color: theme('colors.gray.700');
    color: white;
  }
</style>
