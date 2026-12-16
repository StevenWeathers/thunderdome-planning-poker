<script lang="ts">
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import WikiVerifyBadge from './WikiVerifyBadge.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiVerification } from '../../types/wiki';

  // Whether a page was checked and found right, who did it and until when. Those who can write the page verify it, for
  // a time they choose, and take the verification away. A page that is unverified or past its end shows a banner.
  interface Props {
    /** the API of the page's verification, such as .../wiki/pages/{id}/verification */
    path: string;
    verification: WikiVerification | undefined;
    canManage: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** called once the verification changed, for the page to be read again */
    onChange: () => void;
  }

  let { path, verification, canManage, xfetch, notifications, onChange }: Props = $props();

  const CUSTOM = 'custom';

  let choosing = $state(false);
  let duration = $state('90');
  let customDays = $state('14');
  let busy = $state(false);

  const status = $derived(verification?.status ?? 'unverified');
  const day = (date: string) => new Date(`${date}T00:00:00`).toLocaleDateString();
  const when = (stamp: string) => new Date(stamp).toLocaleDateString();
  const days = $derived(duration === CUSTOM ? Number.parseInt(customDays, 10) : Number.parseInt(duration, 10));
  const valid = $derived(Number.isInteger(days) && days >= 0 && days <= 3650);

  async function verify() {
    busy = true;
    try {
      await xfetch(path, { method: 'PUT', body: { days } });
      notifications.success($LL.wikiVerifyDone());
      choosing = false;
      onChange();
    } catch (error: any) {
      notifications.danger(
        error?.[1]?.status === 409 ? $LL.wikiVerifyNeedsApproval() : $LL.wikiVerifyError(),
      );
    } finally {
      busy = false;
    }
  }

  async function clear() {
    busy = true;
    try {
      await xfetch(path, { method: 'DELETE' });
      notifications.success($LL.wikiVerifyCleared());
      onChange();
    } catch {
      notifications.danger($LL.wikiVerifyError());
    } finally {
      busy = false;
    }
  }
</script>

<div class="mb-3" data-testid="wiki-verification" data-status={status}>
  {#if status !== 'verified'}
    <div
      class="mb-2 rounded-lg border p-3 {status === 'expired'
        ? 'border-red-400 bg-red-50 text-red-900 dark:border-red-700 dark:bg-red-950 dark:text-red-100'
        : 'border-amber-400 bg-amber-50 text-amber-900 dark:border-amber-700 dark:bg-amber-950 dark:text-amber-100'}"
      role="status"
      data-testid="wiki-verify-banner"
    >
      {#if status === 'expired'}
        {$LL.wikiVerifyBannerExpired({ date: day(verification?.verifiedUntil ?? '') })}
      {:else if status === 'expiring'}
        {$LL.wikiVerifyBannerExpiring({ date: day(verification?.verifiedUntil ?? '') })}
      {:else}
        {$LL.wikiVerifyBannerUnverified()}
      {/if}
    </div>
  {/if}
  <div class="flex flex-wrap items-center gap-2 text-sm">
    <WikiVerifyBadge {status} />
    {#if verification?.verifiedAt && verification.verifiedByName}
      <span class="text-gray-600 dark:text-gray-400" data-testid="wiki-verified-by">
        {verification.verifiedUntil
          ? $LL.wikiVerifiedByUntil({
              name: verification.verifiedByName,
              date: when(verification.verifiedAt),
              until: day(verification.verifiedUntil),
            })
          : $LL.wikiVerifiedBy({ name: verification.verifiedByName, date: when(verification.verifiedAt) })}
      </span>
    {/if}
    {#if canManage && !choosing}
      <button
        type="button"
        class="text-blue-600 hover:underline dark:text-sky-400"
        onclick={() => (choosing = true)}
        data-testid="wiki-verify-open"
      >
        {status === 'unverified' ? $LL.wikiVerifyAction() : $LL.wikiVerifyAgain()}
      </button>
      {#if verification?.verifiedAt}
        <button
          type="button"
          class="text-blue-600 hover:underline dark:text-sky-400"
          onclick={clear}
          disabled={busy}
          data-testid="wiki-verify-clear"
        >
          {$LL.wikiVerifyClear()}
        </button>
      {/if}
    {/if}
  </div>
  {#if choosing}
    <form
      class="mt-2 flex flex-wrap items-end gap-3"
      onsubmit={event => {
        event.preventDefault();
        verify();
      }}
      data-testid="wiki-verify-form"
    >
      <div>
        <label class="mb-1 block text-sm font-semibold" for="wikiVerifyLasts">{$LL.wikiVerifyLasts()}</label>
        <SelectInput id="wikiVerifyLasts" bind:value={duration} data-testid="wiki-verify-duration">
          {#each [30, 60, 90] as option (option)}
            <option value={`${option}`}>{$LL.wikiVerifyDays({ days: option })}</option>
          {/each}
          <option value={CUSTOM}>{$LL.wikiVerifyCustom()}</option>
          <option value="0">{$LL.wikiVerifyNoEnd()}</option>
        </SelectInput>
      </div>
      {#if duration === CUSTOM}
        <div>
          <label class="mb-1 block text-sm font-semibold" for="wikiVerifyCustomDays">{$LL.wikiVerifyCustomDays()}</label>
          <TextInput
            id="wikiVerifyCustomDays"
            type="number"
            min="1"
            max="3650"
            bind:value={customDays}
            data-testid="wiki-verify-days"
          />
        </div>
      {/if}
      <SolidButton type="submit" disabled={busy || !valid} testid="wiki-verify-submit">
        {$LL.wikiVerifyAction()}
      </SolidButton>
      <HollowButton onClick={() => (choosing = false)}>{$LL.cancel()}</HollowButton>
    </form>
  {/if}
</div>
