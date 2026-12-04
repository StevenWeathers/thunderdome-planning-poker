<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Roadmap } from '../../types/roadmap';

  interface Props {
    /** the roadmap being edited, null to create one */
    roadmap?: Roadmap | null;
    /** the API path of the owner of the roadmaps */
    apiPrefix: string;
    toggleClose: () => void;
    handleSaved: (roadmap: Roadmap) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { roadmap = null, apiPrefix, toggleClose, handleSaved, xfetch, notifications }: Props = $props();

  const initial = untrack(() => roadmap);
  let name = $state(initial?.name ?? '');
  let description = $state(initial?.description ?? '');
  let saving = $state(false);
  let focusInput: any;

  function onSubmit(event: Event) {
    event.preventDefault();
    saving = true;

    xfetch(initial ? `${apiPrefix}/roadmaps/${initial.id}` : `${apiPrefix}/roadmaps`, {
      method: initial ? 'PUT' : 'POST',
      body: { name, description },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.roadmapSaved());
        handleSaved(result.data);
      })
      .catch(async error => {
        saving = false;
        const code = await apiErrorCode(error);
        notifications.danger(code === 'ROADMAP_EXISTS' ? $LL.roadmapExists() : $LL.roadmapSaveError());
      });
  }

  const formTitle = $derived(roadmap ? $LL.roadmapEdit() : $LL.roadmapCreate());
  const labelClass = 'block text-gray-700 font-bold mb-2 dark:text-gray-400';

  onMount(() => focusInput?.focus());
</script>

<Modal closeModal={toggleClose} ariaLabel={formTitle} widthClasses="md:w-1/2">
  <form onsubmit={onSubmit} name="roadmap" class="space-y-4">
    <div>
      <label class={labelClass} for="roadmapName">{$LL.roadmapName()}</label>
      <TextInput bind:value={name} bind:this={focusInput} id="roadmapName" maxlength={100} required />
    </div>
    <div>
      <label class={labelClass} for="roadmapDescription">{$LL.description()}</label>
      <textarea
        class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
        bind:value={description}
        id="roadmapDescription"
        rows="3"
        maxlength="2000"></textarea>
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="roadmap-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
