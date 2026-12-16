<script lang="ts">
  import { onMount } from 'svelte';

  import SelectInput from '../../forms/SelectInput.svelte';
  import TextInput from '../../forms/TextInput.svelte';
  import { importErrorMessage } from './importErrors';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';

  import type { ApiClient } from '../../../types/apiclient';
  import type { NotificationService } from '../../../types/notifications';
  import type { Connection, IssueContainer } from '../../../types/integration';

  interface Props {
    /** the connection chosen, empty until one is */
    connectionId?: string;
    /** the key of the Jira project chosen, empty until one is */
    containerKey?: string;
    /** called with the Jira project when one is chosen, and with nothing when the choice is cleared */
    onchosen?: (project: IssueContainer | undefined) => void;
    /** keeps the ids of two pickers on a page apart */
    idPrefix?: string;
    /** the tool whose connections and projects are offered, which for GitHub are repositories */
    provider?: 'jira' | 'github' | 'gitlab' | 'forgejo' | 'linear' | 'trello' | 'asana' | 'azure_devops';
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let {
    connectionId = $bindable(''),
    containerKey = $bindable(''),
    onchosen = () => {},
    idPrefix = 'import',
    provider = 'jira',
    xfetch,
    notifications,
  }: Props = $props();

  const github = $derived(provider === 'github');
  const gitlab = $derived(provider === 'gitlab');
  const forgejo = $derived(provider === 'forgejo');
  const linear = $derived(provider === 'linear');
  const trello = $derived(provider === 'trello');
  const asana = $derived(provider === 'asana');
  const azureDevOps = $derived(provider === 'azure_devops');
  const searchLabel = $derived(
    azureDevOps
      ? $LL.azureDevOpsSearchProjectSearch()
      : asana
      ? $LL.asanaSearchProjectSearch()
      : trello
      ? $LL.trelloSearchBoardSearch()
      : linear
      ? $LL.linearSearchTeamSearch()
      : forgejo || github
      ? $LL.githubSearchRepositorySearch()
      : gitlab
        ? $LL.gitlabSearchProjectSearch()
        : $LL.jiraSearchProjectSearch(),
  );

  let connections = $state<Connection[]>([]);
  let loaded = $state(false);
  let jiraProjects = $state<IssueContainer[]>([]);
  let projectQuery = $state('');
  // answers for an earlier connection or search are ignored
  let request = 0;
  let debounce: ReturnType<typeof setTimeout> | undefined;

  const base = () => `/api/users/${$user.id}/connections`;
  // the chosen project is listed even when a search has left it out
  const listed = $derived(
    containerKey !== '' && !jiraProjects.some(p => p.key === containerKey)
      ? [{ key: containerKey, name: containerKey }, ...jiraProjects]
      : jiraProjects,
  );

  const fail = async (error: unknown) => notifications.danger(await importErrorMessage(error, $LL));

  function loadConnections() {
    xfetch(base())
      .then(res => res.json())
      .then(result => {
        // one that needs its token replaced can't be used
        connections = (result.data as Connection[]).filter(
          c => (provider === 'jira' ? c.provider.startsWith('jira_') : c.provider === provider) && c.status === 'ok',
        );
        loaded = true;
      })
      .catch(fail);
  }

  function loadProjects() {
    const current = ++request;
    xfetch(`${base()}/${connectionId}/projects?query=${encodeURIComponent(projectQuery)}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          jiraProjects = result.data;
        }
      })
      .catch(fail);
  }

  function chooseConnection() {
    request++;
    jiraProjects = [];
    projectQuery = '';
    containerKey = '';
    onchosen(undefined);
    if (connectionId !== '') {
      loadProjects();
    }
  }

  function chooseProject() {
    onchosen(jiraProjects.find(p => p.key === containerKey));
  }

  function searchProjects() {
    clearTimeout(debounce);
    debounce = setTimeout(loadProjects, 300);
  }

  onMount(loadConnections);
</script>

{#if loaded && connections.length === 0}
  <p class="text-gray-700 dark:text-gray-300" data-testid="import-no-connection">
    {azureDevOps
      ? $LL.projectImportNoAzureDevOpsConnection()
      : asana
      ? $LL.projectImportNoAsanaConnection()
      : trello
      ? $LL.projectImportNoTrelloConnection()
      : linear
      ? $LL.projectImportNoLinearConnection()
      : forgejo
      ? $LL.projectImportNoForgejoConnection()
      : gitlab
      ? $LL.projectImportNoGitLabConnection()
      : github
        ? $LL.projectImportNoGitHubConnection()
        : $LL.projectImportNoConnection()}
  </p>
{:else}
  <div class="space-y-4">
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="{idPrefix}-connection">
        {$LL.projectImportConnection()}
      </label>
      <SelectInput id="{idPrefix}-connection" bind:value={connectionId} onchange={chooseConnection}>
        <option value="">{$LL.projectImportChooseConnection()}</option>
        {#each connections as connection (connection.id)}
          <option value={connection.id}>{connection.name}</option>
        {/each}
      </SelectInput>
    </div>

    {#if connectionId !== ''}
      <div>
        <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="{idPrefix}-jira-project">
          {azureDevOps ? $LL.projectImportAzureDevOpsProject() : asana ? $LL.projectImportAsanaProject() : trello ? $LL.projectImportTrelloBoard() : linear ? $LL.projectImportLinearTeam() : forgejo ? $LL.projectImportForgejoRepository() : gitlab ? $LL.projectImportGitLabProject() : github ? $LL.projectImportGitHubRepository() : $LL.projectImportJiraProject()}
        </label>
        <div class="flex flex-col sm:flex-row gap-2">
          <div class="sm:w-1/3">
            <TextInput
              aria-label={searchLabel}
              placeholder={searchLabel}
              bind:value={projectQuery}
              oninput={searchProjects}
              autocomplete="off"
            />
          </div>
          <div class="flex-1">
            <SelectInput id="{idPrefix}-jira-project" bind:value={containerKey} onchange={chooseProject}>
              <option value="">{$LL.projectImportChooseProject()}</option>
              {#each listed as jiraProject (jiraProject.key)}
                <option value={jiraProject.key}>
                  {github || gitlab || forgejo || trello || asana || azureDevOps ? jiraProject.name : `${jiraProject.name} (${jiraProject.key})`}
                </option>
              {/each}
            </SelectInput>
          </div>
        </div>
      </div>
    {/if}
  </div>
{/if}
