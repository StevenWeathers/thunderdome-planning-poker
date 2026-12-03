<script lang="ts">
  import { onMount } from 'svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { apiErrorCode } from './itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemFlag } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** the flag being changed, none when the item is being flagged */
    flag: ItemFlag | null;
    onClose: () => void;
    /** after the flag is set or changed */
    onChange?: () => void;
  }

  let { xfetch, notifications, projectPrefix, itemId, flag, onClose, onChange = () => {} }: Props = $props();

  // the longest reason the server keeps
  const maxLength = 500;

  // what the form starts with, later changes to the flag are not read
  // svelte-ignore state_referenced_locally
  let reason = $state(flag?.reason ?? '');
  let saving = $state(false);
  let field = $state<HTMLTextAreaElement>();

  onMount(() => field?.focus());

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving) {
      return;
    }
    saving = true;

    xfetch(`${projectPrefix}/items/${itemId}/flag`, { method: 'PUT', body: { reason: reason.trim() } })
      .then(() => {
        notifications.success($LL.workItemFlagSaved());
        onChange();
        onClose();
      })
      .catch(async error => {
        notifications.danger(
          (await apiErrorCode(error)) === 'ITEM_FLAG_INVALID'
            ? $LL.workItemFlagInvalid({ max: maxLength })
            : $LL.workItemFlagSaveError(),
        );
        saving = false;
      });
  }
</script>

<Modal closeModal={onClose} ariaLabelledby="item-flag-title">
  <form onsubmit={save} data-testid="item-flag-form">
    <h2 id="item-flag-title" class="mb-3 pe-10 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
      {flag ? $LL.workItemFlagEdit() : $LL.workItemFlagAdd()}
    </h2>
    <label for="item-flag-reason" class="block font-semibold text-gray-700 dark:text-gray-300">
      {$LL.workItemFlagReason()}
    </label>
    <textarea
      id="item-flag-reason"
      bind:this={field}
      bind:value={reason}
      maxlength={maxLength}
      rows="4"
      dir="auto"
      class="mt-1 w-full rounded-lg border-2 border-gray-300 bg-white px-3 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300"
    ></textarea>
    <div class="mt-3 flex justify-end gap-2">
      <HollowButton onClick={onClose} testid="item-flag-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving} testid="item-flag-save">
        {$LL.workItemFlagSave()}
      </SolidButton>
    </div>
  </form>
</Modal>
