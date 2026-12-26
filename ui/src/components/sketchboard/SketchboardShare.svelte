<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import ShareLockNotice from '../publicLink/ShareLockNotice.svelte';
  import { isShareLocked } from '../publicLink/shareLock';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardVersion } from '../../types/sketchboard';

  // A sketchboard's view only public link, which shows one of its published versions.
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    path: string;
    onClose: () => void;
  }

  let { xfetch, notifications, path, onClose }: Props = $props();

  let token = $state('');
  // the version the link there is shows, 0 for the newest
  let shows = $state(0);
  let chosen = $state('0');
  let versions = $state.raw<SketchboardVersion[]>([]);
  let canCreate = $state(false);
  let needsSubscription = $state(false);
  let locked = $state(false);
  let lockReason = $state('');
  let loaded = $state(false);
  let saving = $state(false);

  const endpoint = $derived(`${path}/share`);
  const link = $derived(token ? `${window.location.origin}${appRoutes.sharedSketchboard}/${token}` : '');
  const json = (path: string, config?: Parameters<ApiClient>[1]) => xfetch(path, config).then(res => res.json());
  const failed = () => notifications.danger($LL.diagramShareError());

  function load() {
    Promise.all([json(endpoint), json(`${path}/versions`)])
      .then(([share, published]) => {
        ({ token, canCreate, needsSubscription, locked, lockReason } = share.data);
        shows = share.data.version;
        chosen = String(shows);
        versions = published.data ?? [];
        loaded = true;
      })
      .catch(failed);
  }

  function create() {
    saving = true;
    json(endpoint, { body: { version: Number(chosen) } })
      .then(result => {
        token = result.data.token;
        shows = result.data.version;
      })
      .catch(async error => {
        if (await isShareLocked(error)) {
          load();
          return;
        }
        failed();
      })
      .finally(() => (saving = false));
  }

  function stop() {
    saving = true;
    xfetch(endpoint, { method: 'DELETE' })
      .then(() => {
        token = '';
        notifications.success($LL.diagramShareStopped());
      })
      .catch(failed)
      .finally(() => (saving = false));
  }

  const copy = () =>
    navigator.clipboard
      .writeText(link)
      .then(() => notifications.success($LL.diagramShareCopied()))
      .catch(() => notifications.danger($LL.diagramCopyError()));

  onMount(load);
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramShare()} widthClasses="md:w-1/2">
  <div class="space-y-4 pt-4 text-gray-800 dark:text-gray-200" data-testid="sketchboard-share-dialog">
    <h2 class="text-xl font-semibold">{$LL.diagramShare()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.sketchShareHint()}</p>

    {#if locked}
      <ShareLockNotice reason={lockReason} />
      {#if token}
        <HollowButton onClick={stop} disabled={saving} color="red" testid="sketchboard-share-stop">
          {$LL.diagramShareStop()}
        </HollowButton>
      {/if}
    {:else if loaded}
      {#if needsSubscription}
        <p class="text-sm" data-testid="sketchboard-share-subscription">{$LL.diagramShareNeedsSubscription()}</p>
      {/if}
      {#if link}
        <div>
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="sketchShareUrl">
            {$LL.diagramShareUrl()}
          </label>
          <TextInput
            id="sketchShareUrl"
            value={link}
            readonly
            onfocus={(e: FocusEvent) => (e.target as HTMLInputElement).select()}
          />
          <p class="mt-1 text-sm" data-testid="sketchboard-share-shows">
            {shows ? $LL.diagramShareShowsVersion({ version: shows }) : $LL.diagramShareShowsLatest()}
          </p>
        </div>
        <div class="flex flex-wrap gap-2">
          <SolidButton onClick={copy} testid="sketchboard-share-copy">{$LL.diagramShareCopy()}</SolidButton>
          <HollowButton onClick={stop} disabled={saving} color="red" testid="sketchboard-share-stop">
            {$LL.diagramShareStop()}
          </HollowButton>
        </div>
      {/if}
      {#if canCreate && !versions.length}
        <p data-testid="sketchboard-share-unpublished">{$LL.sketchShareUnpublished()}</p>
      {:else if canCreate}
        <div class="flex flex-wrap items-end gap-2">
          <label class="min-w-48 flex-1">
            <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.diagramShareVersion()}</span>
            <SelectInput bind:value={chosen} data-testid="sketchboard-share-version">
              <option value="0">{$LL.diagramShareLatest()}</option>
              {#each versions as entry (entry.version)}
                <option value={String(entry.version)}>{$LL.diagramVersionNumber({ version: entry.version })}</option>
              {/each}
            </SelectInput>
          </label>
          <SolidButton onClick={create} disabled={saving} testid="sketchboard-share-create">
            {link ? $LL.diagramShareNew() : $LL.diagramShareCreate()}
          </SolidButton>
        </div>
      {/if}
    {/if}
  </div>
</Modal>
