<script lang="ts">
  import { onMount } from 'svelte';

  import SolidButton from '../../global/SolidButton.svelte';
  import SelectInput from '../../forms/SelectInput.svelte';
  import TextInput from '../../forms/TextInput.svelte';
  import { importErrorMessage } from './importErrors';
  import { user } from '../../../stores';
  import LL from '../../../i18n/i18n-svelte';

  import type { ApiClient } from '../../../types/apiclient';
  import type { NotificationService } from '../../../types/notifications';
  import type { Connection, IssueContainer } from '../../../types/integration';
  import type { ProjectImport } from '../../../types/projectimport';

  interface Props {
    projectId: string;
    /** called with the import once it has started */
    onstarted: (started: ProjectImport) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, onstarted, xfetch, notifications }: Props = $props();

  let connections = $state<Connection[]>([]);
  let loaded = $state(false);
  let connectionId = $state('');
  let jiraProjects = $state<IssueContainer[]>([]);
  let projectQuery = $state('');
  let containerKey = $state('');
  let starting = $state(false);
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
        connections = (result.data as Connection[]).filter(c => c.provider.startsWith('jira_') && c.status === 'ok');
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
    if (connectionId !== '') {
      loadProjects();
    }
  }

  function searchProjects() {
    clearTimeout(debounce);
    debounce = setTimeout(loadProjects, 300);
  }

  function start(event: Event) {
    event.preventDefault();
    starting = true;
    xfetch(`/api/projects/${projectId}/imports`, { body: { connectionId, containerKey } })
      .then(res => res.json())
      .then(result => onstarted(result.data))
      .catch(fail)
      .finally(() => (starting = false));
  }

  onMount(loadConnections);
</script>

<form onsubmit={start} class="space-y-4" data-testid="import-start">
  <p class="text-gray-700 dark:text-gray-300">{$LL.projectImportIntro()}</p>

  {#if loaded && connections.length === 0}
    <p class="text-gray-700 dark:text-gray-300" data-testid="import-no-connection">{$LL.projectImportNoConnection()}</p>
  {:else}
    <div>
      <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="import-connection">
        {$LL.projectImportConnection()}
      </label>
      <SelectInput id="import-connection" bind:value={connectionId} onchange={chooseConnection}>
        <option value="">{$LL.projectImportChooseConnection()}</option>
        {#each connections as connection (connection.id)}
          <option value={connection.id}>{connection.name}</option>
        {/each}
      </SelectInput>
    </div>

    {#if connectionId !== ''}
      <div>
        <label class="block font-medium text-gray-700 dark:text-gray-300 mb-1" for="import-jira-project">
          {$LL.projectImportJiraProject()}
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
            <SelectInput id="import-jira-project" bind:value={containerKey}>
              <option value="">{$LL.projectImportChooseProject()}</option>
              {#each listed as jiraProject (jiraProject.key)}
                <option value={jiraProject.key}>{jiraProject.name} ({jiraProject.key})</option>
              {/each}
            </SelectInput>
          </div>
        </div>
      </div>
    {/if}

    <div class="text-end">
      <SolidButton type="submit" disabled={connectionId === '' || containerKey === '' || starting} testid="import-read">
        {$LL.projectImportRead()}
      </SolidButton>
    </div>
  {/if}
</form>
