<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ShareLockNotice from '../publicLink/ShareLockNotice.svelte';
  import { isShareLocked } from '../publicLink/shareLock';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    storyboardId: string;
    toggleClose: () => void;
  }

  let { xfetch, notifications, storyboardId, toggleClose }: Props = $props();

  let token = $state('');
  let canCreate = $state(false);
  let needsSubscription = $state(false);
  let loaded = $state(false);
  let forbidden = $state(false);
  let saving = $state(false);
  let locked = $state(false);
  let lockReason = $state('');

  const endpoint = $derived(`/api/storyboards/${storyboardId}/share`);
  const link = $derived(token ? `${window.location.origin}${appRoutes.sharedStoryboard}/${token}` : '');

  function change(method: 'POST' | 'DELETE') {
    saving = true;
    xfetch(endpoint, { method })
      .then(res => res.json())
      .then(result => {
        token = method === 'POST' ? result.data.token : '';
        if (method === 'DELETE') {
          notifications.success($LL.storyboardShareStopped());
        }
      })
      .catch(async error => {
        if (await isShareLocked(error)) {
          load();
          return;
        }
        notifications.danger(
          error?.[1]?.status === 403 ? $LL.storyboardShareForbidden() : $LL.storyboardShareError(),
        );
      })
      .finally(() => {
        saving = false;
      });
  }

  function copy() {
    navigator.clipboard
      .writeText(link)
      .then(() => notifications.success($LL.storyboardShareCopied()))
      .catch(() => notifications.danger($LL.storyboardShareCopyFailed()));
  }

  function load() {
    xfetch(endpoint)
      .then(res => res.json())
      .then(result => {
        token = result.data.token;
        canCreate = result.data.canCreate;
        needsSubscription = result.data.needsSubscription;
        locked = !!result.data.locked;
        lockReason = result.data.lockReason ?? '';
        loaded = true;
      })
      .catch(error => {
        if (error?.[1]?.status === 403) {
          forbidden = true;
        } else {
          notifications.danger($LL.storyboardShareError());
        }
      });
  }

  onMount(load);
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.storyboardShareLink()} widthClasses="md:w-1/2">
  <div class="space-y-4 pt-4 text-gray-800 dark:text-gray-200" data-testid="storyboard-share">
    <h2 class="text-xl font-semibold">{$LL.storyboardShareLink()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardShareHint()}</p>

    {#if forbidden}
      <p data-testid="storyboard-share-forbidden">{$LL.storyboardShareForbidden()}</p>
    {:else if locked}
      <ShareLockNotice reason={lockReason} />
      {#if token}
        <HollowButton onClick={() => change('DELETE')} disabled={saving} color="red" testid="storyboard-share-stop">
          {$LL.storyboardShareStop()}
        </HollowButton>
      {/if}
    {:else if loaded}
      {#if needsSubscription}
        <p class="text-sm" data-testid="storyboard-share-subscription">{$LL.storyboardShareNeedsSubscription()}</p>
      {/if}
      {#if link}
        <div>
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="storyboardShareUrl">
            {$LL.storyboardShareUrl()}
          </label>
          <TextInput
            id="storyboardShareUrl"
            value={link}
            readonly
            onfocus={(e: FocusEvent) => (e.target as HTMLInputElement).select()}
          />
        </div>
        <div class="flex flex-wrap justify-between gap-2">
          <SolidButton onClick={copy} testid="storyboard-share-copy">{$LL.storyboardShareCopy()}</SolidButton>
          <div class="flex flex-wrap gap-2">
            {#if canCreate}
              <HollowButton onClick={() => change('POST')} disabled={saving} testid="storyboard-share-new">
                {$LL.storyboardShareNew()}
              </HollowButton>
            {/if}
            <HollowButton onClick={() => change('DELETE')} disabled={saving} color="red" testid="storyboard-share-stop">
              {$LL.storyboardShareStop()}
            </HollowButton>
          </div>
        </div>
      {:else if canCreate}
        <SolidButton onClick={() => change('POST')} disabled={saving} testid="storyboard-share-create">
          {$LL.storyboardShareCreate()}
        </SolidButton>
      {:else if !needsSubscription}
        <p data-testid="storyboard-share-forbidden">{$LL.storyboardShareForbidden()}</p>
      {/if}
    {/if}
  </div>
</Modal>
