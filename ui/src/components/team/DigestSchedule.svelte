<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { getTimezoneName } from '../../dateUtils';
  import SolidButton from '../global/SolidButton.svelte';
  import Picker from '../timezone-picker/Picker.svelte';
  import SelectInput from '../forms/SelectInput.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DigestSetting } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let setting = $state<DigestSetting | null>(null);

  // 2024-01-07 was a Sunday, which is the first bit
  const weekdays = $derived(
    Array.from({ length: 7 }, (_, day) => ({
      bit: 1 << day,
      label: new Intl.DateTimeFormat($locale, { weekday: 'long' }).format(new Date(2024, 0, 7 + day)),
    })),
  );
  const hours = Array.from({ length: 24 }, (_, hour) => hour);

  function toggleDay(bit: number, on: boolean) {
    if (setting) {
      setting.weekdays = on ? setting.weekdays | bit : setting.weekdays & ~bit;
    }
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (!setting) {
      return;
    }
    xfetch(`${apiPrefix}/digest/settings`, { method: 'PUT', body: setting })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.digestScheduleSaved());
      })
      .catch(() => {
        notifications.danger($LL.digestScheduleSaveError());
      });
  }

  onMount(() => {
    xfetch(`${apiPrefix}/digest/settings`)
      .then(res => res.json())
      .then(result => {
        // a blank zone is saved as the viewer's own, which the picker shows, so that what is shown is what is saved
        setting = { ...result.data, timezone: result.data.timezone || getTimezoneName() };
      })
      .catch(() => {
        notifications.danger($LL.digestScheduleGetError());
      });
  });
</script>

<section class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 md:p-6 mb-4" data-testid="digest-schedule">
  <h2 class="font-semibold font-rajdhani uppercase text-xl mb-2 dark:text-white">{$LL.digestScheduleTitle()}</h2>
  <p class="text-sm text-gray-600 dark:text-gray-400 mb-4">{$LL.digestScheduleDescription()}</p>

  {#if setting}
    <form onsubmit={save} class="space-y-4">
      <label class="flex items-center cursor-pointer select-none" for="digest-enabled">
        <input
          type="checkbox"
          id="digest-enabled"
          class="w-5 h-5 rounded border-2 border-indigo-400 accent-indigo-600 dark:bg-gray-800"
          bind:checked={setting.enabled}
        />
        <span class="ms-2 font-medium text-gray-700 dark:text-gray-300">{$LL.digestScheduleEnabled()}</span>
      </label>

      <fieldset class="space-y-2" disabled={!setting.enabled}>
        <legend class="font-semibold text-gray-700 dark:text-gray-300 mb-1">{$LL.digestScheduleWeekdays()}</legend>
        <div class="flex flex-wrap gap-x-4 gap-y-2">
          {#each weekdays as day (day.bit)}
            <label class="flex items-center select-none" for="digest-day-{day.bit}">
              <input
                type="checkbox"
                id="digest-day-{day.bit}"
                class="w-5 h-5 rounded border-2 border-indigo-400 accent-indigo-600 dark:bg-gray-800"
                checked={(setting.weekdays & day.bit) !== 0}
                onchange={event => toggleDay(day.bit, event.currentTarget.checked)}
              />
              <span class="ms-2 text-gray-700 dark:text-gray-300">{day.label}</span>
            </label>
          {/each}
        </div>

        <div class="md:w-1/3 pt-2">
          <label class="block font-semibold text-gray-700 dark:text-gray-300 mb-1" for="digest-hour">
            {$LL.digestScheduleHour()}
          </label>
          <SelectInput bind:value={setting.sendHour} id="digest-hour" name="digest-hour">
            {#each hours as hour (hour)}
              <option value={hour}>{String(hour).padStart(2, '0')}:00</option>
            {/each}
          </SelectInput>
        </div>

        <div class="pt-2">
          <span class="block font-semibold text-gray-700 dark:text-gray-300 mb-1">{$LL.digestScheduleTimezone()}</span>
          <Picker
            timezone={setting.timezone || null}
            onUpdate={(tz: string | null) => setting && (setting.timezone = tz ?? '')}
          />
        </div>
      </fieldset>

      <SolidButton type="submit" testid="digest-schedule-save" disabled={setting.weekdays === 0}>
        {$LL.save()}
      </SolidButton>
    </form>
  {/if}
</section>
