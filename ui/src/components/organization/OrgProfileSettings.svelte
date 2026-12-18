<script lang="ts">
  import { onMount } from 'svelte';

  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { rememberOrgProfiles } from './orgProfiles.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrganizationProfileCompletion } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let enabled = $state(true);
  let reviewMonths = $state(0);
  let loaded = $state(false);
  let completion = $state<OrganizationProfileCompletion>();

  function loadCompletion() {
    completion = undefined;
    if (!enabled) return;
    xfetch(`${apiPrefix}/profile-completion`)
      .then(res => res.json())
      .then(result => {
        completion = result.data;
      })
      .catch(() => {
        notifications.danger($LL.profileSettingsSaveError());
      });
  }

  function load() {
    xfetch(`${apiPrefix}/profile-settings`)
      .then(res => res.json())
      .then(result => {
        enabled = result.data.enabled;
        reviewMonths = result.data.reviewMonths;
        loaded = true;
        rememberOrgProfiles(apiPrefix, result.data);
        loadCompletion();
      })
      .catch(() => {
        notifications.danger($LL.profileSettingsSaveError());
      });
  }

  function save() {
    xfetch(`${apiPrefix}/profile-settings`, { method: 'PUT', body: { enabled, reviewMonths: Number(reviewMonths) } })
      .then(() => {
        notifications.success($LL.profileSettingsSaved());
        load();
      })
      .catch(() => {
        notifications.danger($LL.profileSettingsSaveError());
        load();
      });
  }

  onMount(load);
</script>

<div class="my-8 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="org-profile-settings">
  <h2 class="mb-1 text-2xl font-semibold font-rajdhani dark:text-white">{$LL.profileSettings()}</h2>
  <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">{$LL.profileSettingsHelp()}</p>
  {#if loaded}
    <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
      <input type="checkbox" bind:checked={enabled} onchange={save} class="rounded border-indigo-400" />
      {$LL.profileSettingsEnable()}
    </label>
    {#if enabled}
      <div class="mt-3 max-w-xs">
        <label for="profile-review-months" class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400">
          {$LL.profileSettingsReminder()}
        </label>
        <SelectInput id="profile-review-months" bind:value={reviewMonths} onchange={save}>
          <option value={0}>{$LL.profileSettingsReminderOff()}</option>
          {#each [3, 6, 12] as months (months)}
            <option value={months}>{$LL.profileSettingsReminderMonths({ months })}</option>
          {/each}
        </SelectInput>
      </div>
      {#if completion}
        <p class="mt-3 text-sm text-gray-600 dark:text-gray-400" data-testid="profile-completion">
          {$LL.profileSettingsCompletion({
            filledIn: completion.filledIn,
            members: completion.members,
            bio: completion.withBio,
            askMeAbout: completion.withAskMeAbout,
          })}
        </p>
      {/if}
    {/if}
  {/if}
</div>
