<script lang="ts">
  import SolidButton from '../../global/SolidButton.svelte';
  import JiraProjectPicker from './JiraProjectPicker.svelte';
  import ImportFileStart from './ImportFileStart.svelte';
  import { importErrorMessage } from './importErrors';
  import { AppConfig } from '../../../config';
  import LL from '../../../i18n/i18n-svelte';

  import type { ApiClient } from '../../../types/apiclient';
  import type { NotificationService } from '../../../types/notifications';
  import type { ProjectImport } from '../../../types/projectimport';

  interface Props {
    projectId: string;
    /** called with the import once it has started */
    onstarted: (started: ProjectImport) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, onstarted, xfetch, notifications }: Props = $props();

  type Source = 'jira' | 'github' | 'gitlab' | 'forgejo' | 'linear' | 'trello' | 'asana' | 'azure_devops' | 'csv' | 'jira_xml' | 'trello_json';

  // what can be imported from, besides a connection to Jira, GitHub, GitLab, Forgejo, Linear, Trello, Asana or Azure DevOps, is up to the instance
  const sources = $derived<{ id: Source; label: string }[]>([
    { id: 'jira', label: $LL.projectImportSourceJira() },
    { id: 'github', label: $LL.projectImportSourceGitHub() },
    { id: 'gitlab', label: $LL.projectImportSourceGitLab() },
    { id: 'forgejo', label: $LL.projectImportSourceForgejo() },
    { id: 'linear', label: $LL.projectImportSourceLinear() },
    { id: 'trello', label: $LL.projectImportSourceTrelloConnection() },
    { id: 'asana', label: $LL.projectImportSourceAsanaConnection() },
    { id: 'azure_devops', label: $LL.projectImportSourceAzureDevOpsConnection() },
    ...(AppConfig.AllowCsvImport ? [{ id: 'csv' as Source, label: $LL.projectImportSourceCsv() }] : []),
    ...(AppConfig.AllowJiraImport ? [{ id: 'jira_xml' as Source, label: $LL.projectImportSourceJiraXml() }] : []),
    { id: 'trello_json', label: $LL.projectImportSourceTrello() },
  ]);

  let source = $state<Source>('jira');
  let connectionId = $state('');
  let containerKey = $state('');
  let starting = $state(false);

  function start(event: Event) {
    event.preventDefault();
    starting = true;
    xfetch(`/api/projects/${projectId}/imports`, { body: { connectionId, containerKey } })
      .then(res => res.json())
      .then(result => onstarted(result.data))
      .catch(async error => notifications.danger(await importErrorMessage(error, $LL)))
      .finally(() => (starting = false));
  }
</script>

<div class="space-y-4">
  {#if sources.length > 1}
    <fieldset class="flex flex-wrap items-center gap-x-6 gap-y-2" data-testid="import-sources">
      <legend class="sr-only">{$LL.projectImportSource()}</legend>
      <span class="font-semibold dark:text-gray-300" aria-hidden="true">{$LL.projectImportSource()}</span>
      {#each sources as option (option.id)}
        <label class="inline-flex items-center gap-2 dark:text-gray-300">
          <input
            type="radio"
            name="import-source"
            value={option.id}
            bind:group={source}
            onchange={() => {
              // a connection or project of one tool means nothing to another
              connectionId = '';
              containerKey = '';
            }}
          />
          {option.label}
        </label>
      {/each}
    </fieldset>
  {/if}

  {#if source === 'csv' || source === 'jira_xml' || source === 'trello_json'}
    {#key source}
      <ImportFileStart {projectId} format={source} {onstarted} {xfetch} {notifications} />
    {/key}
  {:else}
    <form onsubmit={start} class="space-y-4" data-testid="import-start">
      <p class="text-gray-700 dark:text-gray-300">
        {source === 'trello'
          ? $LL.projectImportTrelloConnectionIntro()
          : source === 'azure_devops'
            ? $LL.projectImportAzureDevOpsConnectionIntro()
            : source === 'asana'
            ? $LL.projectImportAsanaConnectionIntro()
            : $LL.projectImportIntro()}
      </p>

      {#key source}
        <JiraProjectPicker
          provider={source === 'github' || source === 'gitlab' || source === 'forgejo' || source === 'linear' || source === 'trello' || source === 'asana' || source === 'azure_devops' ? source : 'jira'}
          bind:connectionId bind:containerKey {xfetch} {notifications} />
      {/key}

      <div class="text-end">
        <SolidButton type="submit" disabled={connectionId === '' || containerKey === '' || starting} testid="import-read">
          {$LL.projectImportRead()}
        </SolidButton>
      </div>
    </form>
  {/if}
</div>
