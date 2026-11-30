<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Release } from '../../types/release';

  interface Props {
    /** the release being edited, null to create one */
    release?: Release | null;
    projectPrefix: string;
    toggleClose: () => void;
    handleSaved: (release: Release) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { release = null, projectPrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => release);
  let name = $state(initial?.name ?? '');
  let description = $state(initial?.description ?? '');
  let startDate = $state(initial?.startDate ?? '');
  let targetDate = $state(initial?.targetDate ?? '');
  let saving = $state(false);
  let focusInput: any;

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(initial ? `${projectPrefix}/releases/${initial.id}` : `${projectPrefix}/releases`, {
      method: initial ? 'PUT' : 'POST',
      body: { name, description, startDate, targetDate },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.releaseSaved());
        handleSaved(result.data);
      })
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        if (code === 'RELEASE_EXISTS') {
          notifications.danger($LL.releaseExists());
        } else if (code === 'RELEASE_INVALID') {
          notifications.danger($LL.releaseDatesInvalid());
        } else {
          notifications.danger($LL.releaseSaveError());
        }
      });
  }

  const formTitle = $derived(release ? $LL.releaseEdit() : $LL.releaseCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => focusInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} name="release" class="space-y-4">
    <div>
      <label class={labelClass} for="releaseName">{$LL.releaseName()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="releaseName" maxlength={100} required />
    </div>
    <div>
      <label class={labelClass} for="releaseDescription">{$LL.description()}</label>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={description}
        id="releaseDescription"
        rows="3"
        maxlength="2000"></textarea>
    </div>
    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class={labelClass} for="releaseStartDate">{$LL.workItemStartDate()}</label>
        <TextInput bind:value={startDate} id="releaseStartDate" type="date" />
      </div>
      <div>
        <label class={labelClass} for="releaseTargetDate">{$LL.releaseTargetDate()}</label>
        <TextInput bind:value={targetDate} id="releaseTargetDate" type="date" min={startDate || undefined} />
      </div>
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="release-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
