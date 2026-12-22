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
    /** where the length is saved */
    url: string;
    /** what the API calls the length */
    field: string;
    weeks: number;
    /** names the card and its button for tests */
    testid: string;
    title: string;
    hint: string;
    label: string;
    savedMessage: string;
    errorMessage: string;
    onSaved: (weeks: number) => void;
  }

  let {
    xfetch,
    notifications,
    url,
    field,
    weeks,
    testid,
    title,
    hint,
    label,
    savedMessage,
    errorMessage,
    onSaved,
  }: Props = $props();

  let value = $state(untrack(() => weeks));
  let saving = $state(false);

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;
    xfetch(url, { method: 'PUT', body: { [field]: Number(value) } })
      .then(res => res.json())
      .then(result => {
        notifications.success(savedMessage);
        onSaved(result.data[field]);
      })
      .catch(() => {
        notifications.danger(errorMessage);
      })
      .finally(() => {
        saving = false;
      });
  }
</script>

<div class="mb-8 rounded-lg bg-white dark:bg-gray-800 shadow p-4 md:p-6" data-testid={testid}>
  <h2 class="mb-2 text-xl font-semibold font-rajdhani uppercase dark:text-white">{title}</h2>
  <p class="mb-4 text-gray-600 dark:text-gray-400">{hint}</p>
  <form onsubmit={onSubmit} class="space-y-4 text-gray-800 dark:text-gray-200">
    <div class="max-w-48">
      <label class="block text-gray-700 font-bold mb-2 dark:text-gray-400" for={field}>{label}</label>
      <TextInput bind:value id={field} type="number" min="1" max="26" required />
    </div>
    <div class="flex justify-end">
      <SolidButton type="submit" disabled={saving} testid={`${testid}-save`}>{$LL.save()}</SolidButton>
    </div>
  </form>
</div>
