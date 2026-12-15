<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import SelectInput from '../forms/SelectInput.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let frequency = $state('');

  function save() {
    xfetch(`${apiPrefix}/digest/me`, { method: 'PUT', body: { frequency } })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.digestChoiceSaved());
      })
      .catch(() => {
        notifications.danger($LL.digestChoiceSaveError());
      });
  }

  onMount(() => {
    xfetch(`${apiPrefix}/digest/me`)
      .then(res => res.json())
      .then(result => {
        frequency = result.data.frequency;
      })
      .catch(() => {
        notifications.danger($LL.digestChoiceGetError());
      });
  });
</script>

<section class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 md:p-6 mb-4" data-testid="digest-choice">
  <h2 class="font-semibold font-rajdhani uppercase text-xl mb-2 dark:text-white">{$LL.digestChoiceTitle()}</h2>
  <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">{$LL.digestChoiceDescription()}</p>
  {#if frequency}
    <label class="block font-semibold text-gray-700 dark:text-gray-300 mb-1" for="digest-frequency">
      {$LL.digestChoiceLabel()}
    </label>
    <div class="md:w-1/2">
      <SelectInput bind:value={frequency} onchange={save} id="digest-frequency" name="digest-frequency">
        <option value="every">{$LL.digestFrequencyEvery()}</option>
        <option value="weekly">{$LL.digestFrequencyWeekly()}</option>
        <option value="off">{$LL.digestFrequencyOff()}</option>
      </SelectInput>
    </div>
  {/if}
</section>
