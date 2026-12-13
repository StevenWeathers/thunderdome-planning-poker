<script lang="ts">
  import HollowButton from '../../global/HollowButton.svelte';
  import SolidButton from '../../global/SolidButton.svelte';
  import { importErrorMessage } from './importErrors';
  import LL from '../../../i18n/i18n-svelte';

  import type { ApiClient } from '../../../types/apiclient';
  import type { NotificationService } from '../../../types/notifications';
  import type { ProjectImport } from '../../../types/projectimport';

  /** the most a file may be, as the server limits it */
  const maxBytes = 10 * 1024 * 1024;

  interface Props {
    projectId: string;
    /** the kind of file, as the server names it */
    format: 'csv' | 'jira_xml' | 'trello_json';
    /** called with the import once it has started */
    onstarted: (started: ProjectImport) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, format, onstarted, xfetch, notifications }: Props = $props();

  let file = $state<File | null>(null);
  let starting = $state(false);

  // what each kind of file is picked by, and how it is introduced
  const kind = $derived(
    {
      csv: { accept: '.csv,text/csv', intro: $LL.projectImportCsvIntro(), label: $LL.projectImportFile() },
      jira_xml: {
        accept: '.xml,text/xml,application/xml',
        intro: $LL.projectImportJiraXmlIntro(),
        label: $LL.projectImportFileXml(),
      },
      trello_json: {
        accept: '.json,application/json',
        intro: $LL.projectImportTrelloIntro(),
        label: $LL.projectImportFileTrello(),
      },
    }[format],
  );

  function pick(event: Event) {
    const chosen = (event.currentTarget as HTMLInputElement).files?.[0] ?? null;
    if (chosen && chosen.size > maxBytes) {
      notifications.danger($LL.projectImportErrorFileTooLarge());
      file = null;
      return;
    }
    file = chosen;
  }

  function start(event: Event) {
    event.preventDefault();
    if (!file) {
      return;
    }
    starting = true;
    // not the file's own type, which a page on another site could send without being asked about
    xfetch(`/api/projects/${projectId}/imports/file?format=${format}`, {
      method: 'POST',
      body: file,
      headers: { 'content-type': 'application/octet-stream' },
    })
      .then(res => res.json())
      .then(result => onstarted(result.data))
      .catch(async error => notifications.danger(await importErrorMessage(error, $LL)))
      .finally(() => (starting = false));
  }
</script>

<form onsubmit={start} class="space-y-4" data-testid="import-file-start">
  <p class="text-gray-700 dark:text-gray-300">
    {kind.intro}
  </p>

  <div class="flex items-center gap-3">
    <HollowButton type="label" color="blue" labelFor="project-import-file">
      {$LL.selectFile()}
      <input
        type="file"
        id="project-import-file"
        class="hidden"
        accept={kind.accept}
        onchange={pick}
        aria-label={kind.label}
        data-testid="import-file-input"
      />
    </HollowButton>
    <span class="text-gray-700 dark:text-gray-300 break-all" data-testid="import-file-name">{file?.name ?? ''}</span>
  </div>

  <div class="text-end">
    <SolidButton type="submit" disabled={file === null || starting} testid="import-file-read">
      {$LL.projectImportRead()}
    </SolidButton>
  </div>
</form>
