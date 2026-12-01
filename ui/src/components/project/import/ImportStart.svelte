<script lang="ts">
  import SolidButton from '../../global/SolidButton.svelte';
  import JiraProjectPicker from './JiraProjectPicker.svelte';
  import { importErrorMessage } from './importErrors';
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

<form onsubmit={start} class="space-y-4" data-testid="import-start">
  <p class="text-gray-700 dark:text-gray-300">{$LL.projectImportIntro()}</p>

  <JiraProjectPicker bind:connectionId bind:containerKey {xfetch} {notifications} />

  <div class="text-end">
    <SolidButton type="submit" disabled={connectionId === '' || containerKey === '' || starting} testid="import-read">
      {$LL.projectImportRead()}
    </SolidButton>
  </div>
</form>
