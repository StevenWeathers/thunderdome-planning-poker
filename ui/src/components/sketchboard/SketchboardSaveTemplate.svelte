<script lang="ts">
  // saves what is on a board for new ones to start from
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    apiPrefix: string;
    sketchboardId: string;
    /** what the template is called unless changed */
    suggested: string;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, sketchboardId, suggested, onClose }: Props = $props();

  // svelte-ignore state_referenced_locally
  let name = $state(suggested);
  let busy = $state(false);

  function submit(event: Event) {
    event.preventDefault();
    busy = true;
    xfetch(`${apiPrefix}/sketchboard-templates`, { method: 'POST', body: { name, sketchboardId } })
      .then(() => {
        notifications.success($LL.sketchTemplateSaved());
        onClose();
      })
      .catch(async error => {
        busy = false;
        const code = await apiErrorCode(error);
        notifications.danger(
          code === 'SKETCHBOARD_TEMPLATE_EXISTS' ? $LL.sketchTemplateExists() : $LL.sketchTemplateError(),
        );
      });
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.sketchSaveTemplate()} widthClasses="md:w-1/2">
  <form onsubmit={submit} class="space-y-4 pt-8">
    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="sketchboardTemplateName">
        {$LL.sketchTemplateName()}
      </label>
      <TextInput bind:value={name} id="sketchboardTemplateName" maxlength={100} required />
    </div>
    <div class="text-right">
      <SolidButton type="submit" disabled={busy || !name.trim()} testid="sketchboard-template-save">
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
