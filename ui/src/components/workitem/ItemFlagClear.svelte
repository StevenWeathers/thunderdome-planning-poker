<script lang="ts">
  import { onMount } from 'svelte';
  import { Flag } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { apiErrorCode } from './itemLookups';
  import { formatAge } from '../../dateUtils';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemFlag } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** the flag being cleared */
    flag: ItemFlag;
    onClose: () => void;
    /** after the flag is cleared */
    onChange?: () => void;
  }

  let { xfetch, notifications, projectPrefix, itemId, flag, onClose, onChange = () => {} }: Props = $props();

  // the longest reason the server keeps
  const maxLength = 500;

  let reason = $state('');
  let saving = $state(false);
  let field = $state<HTMLTextAreaElement>();

  onMount(() => field?.focus());

  function clear(event: SubmitEvent) {
    event.preventDefault();
    if (saving) {
      return;
    }
    saving = true;

    xfetch(`${projectPrefix}/items/${itemId}/flag`, { method: 'DELETE', body: { reason: reason.trim() } })
      .then(() => {
        notifications.success($LL.workItemFlagCleared());
        onChange();
        onClose();
      })
      .catch(async error => {
        notifications.danger(
          (await apiErrorCode(error)) === 'ITEM_FLAG_INVALID'
            ? $LL.workItemFlagInvalid({ max: maxLength })
            : $LL.workItemFlagClearError(),
        );
        saving = false;
      });
  }
</script>

<Modal closeModal={onClose} ariaLabelledby="item-flag-clear-title">
  <form onsubmit={clear} data-testid="item-flag-clear-form">
    <h2
      id="item-flag-clear-title"
      class="mb-2 flex items-center gap-2 pe-10 text-2xl font-semibold font-rajdhani uppercase dark:text-white"
    >
      <Flag class="h-6 w-6 text-amber-600 dark:text-amber-400" fill="currentColor" aria-hidden="true" />
      {$LL.workItemFlagged()}
    </h2>
    {#if flag.reason}
      <p class="whitespace-pre-line break-words dark:text-gray-200" dir="auto" data-testid="item-flag-reason">
        {flag.reason}
      </p>
    {/if}
    <p class="mb-3 text-sm text-gray-500 dark:text-gray-400">
      {#if flag.flaggedByName}
        {$LL.workItemFlagBy({ name: flag.flaggedByName })} ·
      {/if}
      <time datetime={flag.flaggedAt} title={new Date(flag.flaggedAt).toLocaleString()}>
        {formatAge(flag.flaggedAt, $locale)}
      </time>
    </p>

    <label for="item-flag-clear-reason" class="block font-semibold text-gray-700 dark:text-gray-300">
      {$LL.workItemFlagClearReason()}
    </label>
    <textarea
      id="item-flag-clear-reason"
      bind:this={field}
      bind:value={reason}
      maxlength={maxLength}
      rows="3"
      dir="auto"
      class="mt-1 w-full rounded-lg border-2 border-gray-300 bg-white px-3 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300"
    ></textarea>
    <div class="mt-3 flex justify-end gap-2">
      <HollowButton onClick={onClose} testid="item-flag-clear-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving} testid="item-flag-clear">
        {$LL.workItemFlagClear()}
      </SolidButton>
    </div>
  </form>
</Modal>
