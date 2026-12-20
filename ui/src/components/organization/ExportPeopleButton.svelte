<script lang="ts">
  import { Download } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  let exporting = $state(false);

  // fetched rather than linked to, so that a refusal is told instead of being saved as the file
  async function exportPeople() {
    exporting = true;
    try {
      const response = await xfetch(`/api/organizations/${organizationId}/people/export`);
      const link = document.createElement('a');
      link.href = URL.createObjectURL(await response.blob());
      link.download = 'organization-people.zip';
      link.click();
      URL.revokeObjectURL(link.href);
    } catch (error: any) {
      notifications.danger(error?.[1]?.status === 429 ? $LL.orgExportPeopleBusy() : $LL.orgExportPeopleError());
    } finally {
      exporting = false;
    }
  }
</script>

<HollowButton onClick={exportPeople} disabled={exporting} testid="export-people">
  <Download class="inline-block h-4 w-4 me-1" />
  {$LL.orgExportPeople()}
</HollowButton>
