<script lang="ts">
  import { onMount } from 'svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import JiraSearchForm from './JiraSearchForm.svelte';
  import GitHubSearchForm from '../github/GitHubSearchForm.svelte';
  import GitLabSearchForm from '../gitlab/GitLabSearchForm.svelte';
  import ForgejoSearchForm from '../forgejo/ForgejoSearchForm.svelte';
  import LinearSearchForm from '../linear/LinearSearchForm.svelte';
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
    handleImport: (connectionId: string, issues: ExternalIssue[], includeImages: boolean) => Promise<void>;
    onConnectionSelected?: () => void;
    /** the tool whose issues are searched, with the connections to it */
    provider?: 'jira' | 'github' | 'gitlab' | 'forgejo' | 'linear';
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { handleImport, onConnectionSelected = () => {}, provider = 'jira', notifications, xfetch }: Props = $props();

  const github = $derived(provider === 'github');
  const gitlab = $derived(provider === 'gitlab');
  const forgejo = $derived(provider === 'forgejo');
  const linear = $derived(provider === 'linear');

  let connections = $state<Connection[]>([]);
  let loaded = $state(false);
  let selected = $state('');
  let jqlError = $state('');
  let issues = $state<ExternalIssue[]>([]);
  let importedKeys = $state<string[]>([]);
  let importing = $state(false);
  // off for every import, as everyone in the game then sees the images
  let includeImages = $state(false);
  let searchCompleted = $state(false);
  let loadingMore = $state(false);
  let nextCursor = $state('');
  // later pages must use the query that was searched, not what has since been chosen
  let searchedJQL = '';
  // an answer for an earlier search or connection must not be shown
  let request = 0;

  const selectLabel = $derived(
    linear
      ? $LL.linearImportSelect()
      : forgejo
      ? $LL.forgejoImportSelect()
      : gitlab
        ? $LL.gitlabImportSelect()
        : github
          ? $LL.githubImportSelect()
          : $LL.jiraImportSelect(),
  );
  const isGuest = $derived($user.rank === 'GUEST');
  const canUse = $derived(!isGuest && (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)));
  const remaining = $derived(issues.filter(issue => !importedKeys.includes(issue.key)));

  const path = () => `/api/users/${$user.id}/connections`;

  function loadConnections() {
    xfetch(path())
      .then(res => res.json())
      .then(result => {
        connections = (result.data as Connection[]).filter(c =>
          provider === 'jira' ? c.provider.startsWith('jira_') : c.provider === provider,
        );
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

  function search(jql: string) {
    resetResults();
    searchedJQL = jql;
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
    handleImport(selected, chosen, includeImages)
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
    {linear
      ? $LL.linearImportNoConnection()
      : forgejo
      ? $LL.forgejoImportNoConnection()
      : gitlab
        ? $LL.gitlabImportNoConnection()
        : github
          ? $LL.githubImportNoConnection()
          : $LL.jiraImportNoConnection()}
    <a href="{appRoutes.profile}?tab=connections" class="info-banner-link" target="_blank">{$LL.jiraImportProfileLink()}</a>
  </p>
{:else if loaded}
  <div class="select-wrapper">
    <SelectInput
      id="{provider}-connection"
      aria-label={selectLabel}
      bind:value={selected}
      onchange={() => {
        resetResults();
        onConnectionSelected();
      }}
    >
      <option value="" disabled>{selectLabel}</option>
      {#each connections as connection (connection.id)}
        <option value={connection.id} disabled={connection.status === 'reconnect'}>
          {connection.name}{connection.status === 'reconnect' ? ` (${$LL.connectionStatusReconnect()})` : ''}
        </option>
      {/each}
    </SelectInput>
  </div>

  {#if selected !== ''}
    {#if AppConfig.FeatureStoryImageImport}
      <label class="flex items-start gap-2 mb-4 cursor-pointer text-gray-700 dark:text-gray-300">
        <input type="checkbox" class="mt-1 w-5 h-5 rounded border-indigo-400" bind:checked={includeImages} />
        <span>
          <span class="font-medium">{$LL.jiraImportIncludeImages()}</span>
          <span class="block text-sm text-gray-600 dark:text-gray-400">{$LL.jiraImportIncludeImagesHint()}</span>
        </span>
      </label>
    {/if}
    {#if linear}
      <LinearSearchForm connectionId={selected} onsearch={search} {xfetch} {notifications} />
    {:else if forgejo}
      <ForgejoSearchForm connectionId={selected} onsearch={search} {xfetch} {notifications} />
    {:else if gitlab}
      <GitLabSearchForm connectionId={selected} onsearch={search} {xfetch} {notifications} />
    {:else if github}
      <GitHubSearchForm connectionId={selected} onsearch={search} {xfetch} {notifications} />
    {:else}
      <JiraSearchForm connectionId={selected} onsearch={search} {xfetch} {notifications} />
    {/if}

    <div class="stories-wrapper">
      {#if searchCompleted && issues.length === 0 && jqlError === ''}
        <p class="no-stories-message">
          {$LL.jiraImportNoResults()}
          <span class="block not-italic text-sm">{$LL.jiraSearchNoResultsHint()}</span>
        </p>
      {/if}
      {#if issues.length > 0 && remaining.length === 0 && nextCursor === ''}
        <p class="all-imported-message">{$LL.jiraImportAllImported()}</p>
      {/if}
      {#if remaining.length > 0}
        <div class="search-result-header">
          <span class="text-lg font-semibold">{$LL.jiraImportResults({ count: remaining.length })}</span>
          <SolidButton onClick={() => importChosen(remaining)} disabled={importing} testid="{provider}-import-all">
            {$LL.jiraImportAll()}
          </SolidButton>
        </div>
      {/if}
      {#each remaining as issue (issue.key)}
        <div class="story-item" data-testid="{provider}-issue">
          <div>
            <div>[{issue.key}] {issue.title}</div>
            {#if issue.type || issue.priority}
              <div class="text-sm text-gray-600 dark:text-gray-400">
                {[issue.type, issue.priority].filter(Boolean).join(' · ')}
              </div>
            {/if}
          </div>
          <div>
            <SolidButton onClick={() => importChosen([issue])} disabled={importing} testid="{provider}-import">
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
          <SolidButton onClick={loadMore} disabled={loadingMore} testid="{provider}-load-more">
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
