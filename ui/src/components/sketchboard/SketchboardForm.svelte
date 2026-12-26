<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard } from '../../types/sketchboard';

  interface Props {
    /** the sketchboard being renamed, null to create one */
    sketchboard?: Sketchboard | null;
    /** the API path of the owner of the sketchboards */
    apiPrefix: string;
    toggleClose: () => void;
    /** a new sketchboard is given, a renamed one is not */
    handleSaved: (created?: Sketchboard) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { sketchboard = null, apiPrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => sketchboard);
  let name = $state(initial?.name ?? '');
  let description = $state(initial?.description ?? '');
  let saving = $state(false);
  let focusInput: any;

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(initial ? `${apiPrefix}/sketchboards/${initial.id}` : `${apiPrefix}/sketchboards`, {
      method: initial ? 'PUT' : 'POST',
      body: { name, description },
    })
      .then(res => res.json())
      .then(result => handleSaved(initial ? undefined : result.data))
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        notifications.danger(code === 'SKETCHBOARD_LIMIT_REACHED' ? $LL.sketchboardLimit() : $LL.sketchboardSaveError());
      });
  }

  const formTitle = $derived(sketchboard ? $LL.sketchboardEdit() : $LL.sketchboardCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => focusInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} name="sketchboard" class="space-y-4">
    <div>
      <label class={labelClass} for="sketchboardName">{$LL.sketchboardName()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="sketchboardName" maxlength={100} required />
    </div>
    <div>
      <label class={labelClass} for="sketchboardDescription">{$LL.description()}</label>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={description}
        id="sketchboardDescription"
        rows="3"
        maxlength="2000"></textarea>
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="sketchboard-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
