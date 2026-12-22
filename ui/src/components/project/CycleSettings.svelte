<script lang="ts">
  import { untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    cycleWeeks: number;
    onSaved: (cycleWeeks: number) => void;
  }

  let { xfetch, notifications, projectId, cycleWeeks, onSaved }: Props = $props();

  let weeks = $state(untrack(() => cycleWeeks));
  let saving = $state(false);

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;
    xfetch(`/api/projects/${projectId}/cycle-settings`, { method: 'PUT', body: { cycleWeeks: Number(weeks) } })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.cycleSettingsSaved());
        onSaved(result.data.cycleWeeks);
      })
      .catch(() => {
        notifications.danger($LL.cycleSettingsSaveError());
      })
      .finally(() => {
        saving = false;
      });
  }
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid="cycle-settings">
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.projectFeatureCycles()}</h2>
  <p class="mb-4 text-gray-600 dark:text-gray-400">{$LL.cycleLengthHint()}</p>
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <div class="max-w-48">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for="cycleWeeks">{$LL.cycleLength()}</label>
      <TextInput bind:value={weeks} id="cycleWeeks" type="number" min="1" max="26" required />
    </div>
    <div class="flex justify-end">
      <SolidButton type="submit" disabled={saving} testid="cycle-settings-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</div>
