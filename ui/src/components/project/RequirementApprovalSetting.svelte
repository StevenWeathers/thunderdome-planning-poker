<script lang="ts">
  import { untrack } from 'svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    /** whether the project asks for sign-off of its requirements */
    enabled: boolean;
    onSaved: (enabled: boolean) => void;
  }

  let { xfetch, notifications, projectId, enabled, onSaved }: Props = $props();

  let checked = $state(untrack(() => enabled));
  let saving = $state(false);

  function change(event: Event) {
    const box = event.currentTarget as HTMLInputElement;
    const next = box.checked;
    saving = true;
    xfetch(`/api/projects/${projectId}/requirement-approval`, { method: 'PUT', body: { enabled: next } })
      .then(() => {
        checked = next;
        notifications.success($LL.requirementApprovalSaved());
        onSaved(next);
      })
      .catch(error => {
        // the box was ticked by the person, so it is put back by hand
        checked = box.checked = !next;
        const status = error?.[1]?.status;
        notifications.danger(
          status === 403 ? $LL.requirementApprovalSubscription() : $LL.requirementApprovalError({ code: String(status ?? '') }),
        );
      })
      .finally(() => (saving = false));
  }
</script>

<div class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800 md:p-6" data-testid="requirement-approval-setting">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.requirementApprovalTitle()}</h2>
  <p class="mb-4 text-gray-700 dark:text-gray-300">{$LL.requirementApprovalDescription()}</p>
  <label class="flex items-center gap-2 font-bold text-gray-700 dark:text-gray-300">
    <input type="checkbox" {checked} disabled={saving} onchange={change} data-testid="requirement-approval-enabled" />
    {$LL.requirementApprovalEnable()}
  </label>
</div>
