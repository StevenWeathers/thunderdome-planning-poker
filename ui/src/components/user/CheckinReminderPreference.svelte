<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    userId: string;
  }

  let { xfetch, notifications, userId }: Props = $props();

  let reminders = $state<boolean | null>(null);
  const path = $derived(`/api/users/${userId}/notifications/checkin-reminders`);

  function save(checked: boolean) {
    const previous = reminders;
    reminders = checked;

    xfetch(path, { method: 'PUT', body: { reminders: checked } })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.checkinReminderPreferenceSaved());
      })
      .catch(() => {
        reminders = previous;
        notifications.danger($LL.checkinReminderPreferenceSaveError());
      });
  }

  onMount(() => {
    xfetch(path)
      .then(res => res.json())
      .then(result => {
        reminders = result.data.reminders;
      })
      .catch(() => {
        notifications.danger($LL.checkinReminderPreferenceGetError());
      });
  });
</script>

<div class="mb-4 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800 md:p-6" data-testid="checkin-reminder-preference">
  <h2 class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">{$LL.checkinReminder()}</h2>

  {#if reminders !== null}
    <label class="flex cursor-pointer select-none items-center" for="checkin-reminders">
      <input
        type="checkbox"
        id="checkin-reminders"
        class="h-5 w-5 rounded border-2 border-indigo-400 accent-indigo-600 dark:bg-gray-800"
        checked={reminders}
        onchange={event => save(event.currentTarget.checked)}
      />
      <span class="ms-2 font-medium text-gray-700 dark:text-gray-300">{$LL.checkinReminderPreference()}</span>
    </label>
  {/if}
</div>
