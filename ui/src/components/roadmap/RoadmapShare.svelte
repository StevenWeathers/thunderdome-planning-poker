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
    roadmapPrefix: string;
    toggleClose: () => void;
  }

  let { xfetch, notifications, roadmapPrefix, toggleClose }: Props = $props();

  let token = $state('');
  let loaded = $state(false);
  let saving = $state(false);
  let locked = $state(false);
  let lockReason = $state('');

  const link = $derived(token ? `${window.location.origin}${appRoutes.sharedRoadmap}/${token}` : '');

  function change(method: 'POST' | 'DELETE') {
    saving = true;
    xfetch(`${roadmapPrefix}/share`, { method })
      .then(res => res.json())
      .then(result => {
        token = method === 'POST' ? result.data.token : '';
        if (method === 'DELETE') {
          notifications.success($LL.roadmapShareStopped());
        }
      })
      .catch(async error => {
        if (await isShareLocked(error)) {
          load();
          return;
        }
        notifications.danger($LL.roadmapShareError());
      })
      .finally(() => {
        saving = false;
      });
  }

  function copy() {
    navigator.clipboard
      .writeText(link)
      .then(() => notifications.success($LL.roadmapShareCopied()))
      .catch(() => notifications.danger($LL.roadmapShareError()));
  }

  function load() {
    xfetch(`${roadmapPrefix}/share`)
      .then(res => res.json())
      .then(result => {
        token = result.data.token;
        locked = !!result.data.locked;
        lockReason = result.data.lockReason ?? '';
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.roadmapShareError());
      });
  }

  onMount(load);
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.roadmapShare()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.roadmapShare()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.roadmapShareHint()}</p>

    {#if loaded}
      {#if locked}
        <ShareLockNotice reason={lockReason} />
        {#if token}
          <HollowButton onClick={() => change('DELETE')} disabled={saving} color="red" testid="roadmap-share-stop">
            {$LL.roadmapShareStop()}
          </HollowButton>
        {/if}
      {:else if link}
        <div>
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="roadmapShareLink">
            {$LL.roadmapShareLink()}
          </label>
          <TextInput id="roadmapShareLink" value={link} readonly onfocus={(e: FocusEvent) => (e.target as HTMLInputElement).select()} />
        </div>
        <div class="flex flex-wrap justify-between gap-2">
          <SolidButton onClick={copy} testid="roadmap-share-copy">{$LL.roadmapShareCopy()}</SolidButton>
          <div class="flex flex-wrap gap-2">
            <HollowButton onClick={() => change('POST')} disabled={saving} testid="roadmap-share-new">
              {$LL.roadmapShareNew()}
            </HollowButton>
            <HollowButton onClick={() => change('DELETE')} disabled={saving} color="red" testid="roadmap-share-stop">
              {$LL.roadmapShareStop()}
            </HollowButton>
          </div>
        </div>
      {:else}
        <SolidButton onClick={() => change('POST')} disabled={saving} testid="roadmap-share-create">
          {$LL.roadmapShareCreate()}
        </SolidButton>
      {/if}
    {/if}
  </div>
</Modal>
