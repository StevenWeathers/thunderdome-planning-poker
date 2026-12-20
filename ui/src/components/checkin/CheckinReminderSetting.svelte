<script lang="ts">
  import { Bell } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    teamPrefix: string;
  }

  let { xfetch, notifications, teamPrefix }: Props = $props();

  let setting = $state<{ enabled: boolean; sendTime: string; timeZone: string } | null>(null);
  let open = $state(false);

  // read each time it is opened, as the team's time zone may have changed
  function show() {
    open = true;
    setting = null;
    xfetch(`${teamPrefix}/checkin-reminder`)
      .then(res => res.json())
      .then(result => {
        setting = result.data;
      })
      .catch(() => {
        open = false;
        notifications.danger($LL.checkinReminderGetError());
      });
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!setting) {
      return;
    }
    const body = { enabled: setting.enabled, sendTime: setting.sendTime };
    xfetch(`${teamPrefix}/checkin-reminder`, { method: 'PUT', body })
      .then(res => res.json())
      .then(() => {
        open = false;
        notifications.success($LL.checkinReminderSaved());
      })
      .catch(() => {
        notifications.danger($LL.checkinReminderSaveError());
      });
  }
</script>

<button
  type="button"
  class="inline-flex items-center gap-2 rounded-full border border-slate-200 bg-slate-50 px-3 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-400 dark:border-gray-600 dark:bg-gray-800 dark:text-slate-200 dark:hover:bg-gray-700/80"
  aria-haspopup="dialog"
  data-testid="checkin-reminder"
  onclick={show}
>
  <Bell class="h-4 w-4" aria-hidden="true" />
  {$LL.checkinReminder()}
</button>

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={$LL.checkinReminder()}>
    <h2 class="mb-2 font-rajdhani text-xl font-semibold uppercase dark:text-white">{$LL.checkinReminder()}</h2>
    <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.checkinReminderDescription()}</p>

    {#if setting}
      <form onsubmit={save} class="space-y-4">
        <label class="flex cursor-pointer select-none items-center" for="checkin-reminder-enabled">
          <input
            type="checkbox"
            id="checkin-reminder-enabled"
            class="h-5 w-5 rounded border-2 border-indigo-400 accent-indigo-600 dark:bg-gray-800"
            bind:checked={setting.enabled}
          />
          <span class="ms-2 font-medium text-gray-700 dark:text-gray-300">{$LL.checkinReminderEnabled()}</span>
        </label>

        <div>
          <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="checkin-reminder-time">
            {$LL.checkinReminderTime()}
          </label>
          <input
            type="time"
            id="checkin-reminder-time"
            class="rounded border-2 border-gray-300 bg-white px-3 py-2 text-gray-800 dark:border-gray-600 dark:bg-gray-900 dark:text-gray-200 dark:[color-scheme:dark]"
            bind:value={setting.sendTime}
            required
          />
          <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
            {$LL.checkinReminderZone({ timezone: setting.timeZone })}
          </p>
        </div>

        <SolidButton type="submit" testid="checkin-reminder-save">{$LL.save()}</SolidButton>
      </form>
    {/if}
  </Modal>
{/if}
