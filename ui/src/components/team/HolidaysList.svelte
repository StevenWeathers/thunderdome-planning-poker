<script lang="ts">
  import { onMount } from 'svelte';
  import { Trash2 } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Holiday, HolidayScope } from '../../types/availability';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the team, department or organization the holidays belong to */
    apiPrefix: string;
    /** the level the holidays are set at, holidays from above it are listed but can't be removed here */
    ownScope: HolidayScope;
    /** admins of the level add and remove its holidays */
    canManage?: boolean;
  }

  let { xfetch, notifications, apiPrefix, ownScope, canManage = false }: Props = $props();

  let holidays = $state<Holiday[]>([]);
  let name = $state('');
  let date = $state('');
  let saving = $state(false);

  const scopeLabel = (scope: HolidayScope) =>
    scope === 'team'
      ? $LL.holidayScopeTeam()
      : scope === 'department'
        ? $LL.holidayScopeDepartment()
        : $LL.holidayScopeOrganization();
  const formatDate = (value: string) =>
    new Date(`${value}T00:00:00Z`).toLocaleDateString($locale, { dateStyle: 'medium', timeZone: 'UTC' });

  function load() {
    xfetch(`${apiPrefix}/holidays`)
      .then(res => res.json())
      .then(result => {
        holidays = result.data;
      })
      .catch(() => notifications.danger($LL.holidaysGetError()));
  }

  function add(event: Event) {
    event.preventDefault();
    saving = true;
    xfetch(`${apiPrefix}/holidays`, { method: 'POST', body: { name: name.trim(), date } })
      .then(() => {
        notifications.success($LL.holidayAdded());
        name = '';
        date = '';
        load();
      })
      .catch(() => notifications.danger($LL.holidayAddError()))
      .finally(() => (saving = false));
  }

  function remove(holiday: Holiday) {
    xfetch(`${apiPrefix}/holidays/${holiday.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.holidayRemoved());
        load();
      })
      .catch(() => notifications.danger($LL.holidayRemoveError()));
  }

  onMount(load);
</script>

<section class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" aria-labelledby="holidays-heading" data-testid="holidays">
  <h2 id="holidays-heading" class="mb-1 font-rajdhani text-xl font-semibold uppercase dark:text-white">
    {$LL.holidays()}
  </h2>
  <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.holidaysDescription()}</p>

  {#if holidays.length === 0}
    <p class="py-3 text-gray-600 dark:text-gray-400">{$LL.holidayNone()}</p>
  {:else}
    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each holidays as holiday (holiday.id)}
        <li class="flex items-center gap-3 py-2" data-testid="holiday-{holiday.id}">
          <span class="w-36 shrink-0 text-gray-700 dark:text-gray-300">{formatDate(holiday.date)}</span>
          <span class="grow font-semibold dark:text-white">{holiday.name}</span>
          <span class="rounded bg-gray-100 px-2 py-0.5 text-xs uppercase text-gray-700 dark:bg-gray-700 dark:text-gray-300">
            {scopeLabel(holiday.scope)}
          </span>
          {#if canManage && holiday.scope === ownScope}
            <button
              type="button"
              class="text-red-500 hover:text-red-700 dark:text-red-400"
              aria-label="{$LL.remove()}: {holiday.name}"
              onclick={() => remove(holiday)}
              data-testid="holiday-remove-{holiday.id}"
            >
              <Trash2 class="h-5 w-5" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#if canManage}
    <form class="mt-4 flex flex-wrap items-end gap-3" onsubmit={add}>
      <div class="grow">
        <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="holiday-name">
          {$LL.holidayName()}
        </label>
        <TextInput id="holiday-name" bind:value={name} maxlength="100" required data-testid="holiday-name" />
      </div>
      <div>
        <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="holiday-date">
          {$LL.holidayDate()}
        </label>
        <TextInput id="holiday-date" type="date" bind:value={date} required data-testid="holiday-date" />
      </div>
      <SolidButton type="submit" disabled={saving} testid="holiday-add">{$LL.holidayAdd()}</SolidButton>
    </form>
  {/if}
</section>
