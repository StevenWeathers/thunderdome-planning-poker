<script lang="ts">
  import { Flag } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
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
    flag: ItemFlag | null;
    /** an archived item, or one a viewer looks at, keeps its flag as it is */
    readOnly?: boolean;
    /** after the flag is set, changed or cleared */
    onChange?: () => void;
  }

  let { xfetch, notifications, projectPrefix, itemId, flag, readOnly = false, onChange = () => {} }: Props = $props();

  // the longest reason the server keeps
  const maxLength = 500;

  let editing = $state(false);
  let reason = $state('');
  let saving = $state(false);
  let field = $state<HTMLTextAreaElement>();

  const url = $derived(`${projectPrefix}/items/${itemId}/flag`);

  function edit() {
    reason = flag?.reason ?? '';
    editing = true;
    // after the form is shown
    queueMicrotask(() => field?.focus());
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving || reason.trim() === '') {
      return;
    }
    saving = true;

    xfetch(url, { method: 'PUT', body: { reason: reason.trim() } })
      .then(() => {
        editing = false;
        notifications.success($LL.workItemFlagSaved());
        onChange();
      })
      .catch(async error => {
        notifications.danger(
          (await apiErrorCode(error)) === 'ITEM_FLAG_INVALID'
            ? $LL.workItemFlagInvalid({ max: maxLength })
            : $LL.workItemFlagSaveError(),
        );
      })
      .finally(() => (saving = false));
  }

  function clear() {
    xfetch(url, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.workItemFlagCleared());
        onChange();
      })
      .catch(() => {
        notifications.danger($LL.workItemFlagClearError());
      });
  }
</script>

{#if editing && !readOnly}
  <form
    class="rounded-lg border border-amber-300 bg-amber-50 p-4 dark:border-amber-700 dark:bg-amber-950"
    onsubmit={save}
    data-testid="item-flag-form"
  >
    <label for="item-flag-reason" class="block font-semibold text-amber-900 dark:text-amber-100">
      {$LL.workItemFlagReason()}
    </label>
    <textarea
      id="item-flag-reason"
      bind:this={field}
      bind:value={reason}
      maxlength={maxLength}
      rows="3"
      dir="auto"
      required
      class="mt-1 w-full rounded-lg border-2 border-gray-300 bg-white px-3 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-600 dark:bg-gray-700 dark:text-gray-300"
    ></textarea>
    <div class="mt-2 flex flex-wrap items-center gap-2">
      <SolidButton type="submit" disabled={saving || reason.trim() === ''} testid="item-flag-save">
        {$LL.workItemFlagSave()}
      </SolidButton>
      <HollowButton onClick={() => (editing = false)} testid="item-flag-cancel">{$LL.cancel()}</HollowButton>
    </div>
  </form>
{:else if flag}
  <div
    class="flex flex-wrap items-start gap-3 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-100"
    data-testid="item-flag"
  >
    <Flag class="mt-1 h-5 w-5 shrink-0" aria-hidden="true" />
    <div class="min-w-0 flex-1">
      <p class="font-semibold uppercase">{$LL.workItemFlagged()}</p>
      <p class="whitespace-pre-line break-words" dir="auto" data-testid="item-flag-reason">{flag.reason}</p>
      <p class="mt-1 text-sm text-amber-800 dark:text-amber-200">
        {#if flag.flaggedByName}
          {$LL.workItemFlagBy({ name: flag.flaggedByName })} ·
        {/if}
        <time datetime={flag.flaggedAt} title={new Date(flag.flaggedAt).toLocaleString()}>
          {formatAge(flag.flaggedAt, $locale)}
        </time>
      </p>
    </div>
    {#if !readOnly}
      <div class="flex flex-wrap gap-2">
        <HollowButton onClick={edit} testid="item-flag-edit">{$LL.workItemFlagEdit()}</HollowButton>
        <HollowButton onClick={clear} testid="item-flag-clear">{$LL.workItemFlagClear()}</HollowButton>
      </div>
    {/if}
  </div>
{:else if !readOnly}
  <div>
    <HollowButton onClick={edit} testid="item-flag-add">
      <span class="inline-flex items-center gap-1">
        <Flag class="h-4 w-4" aria-hidden="true" />
        {$LL.workItemFlagAdd()}
      </span>
    </HollowButton>
  </div>
{/if}
