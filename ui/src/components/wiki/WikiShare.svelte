<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    // the page's share API
    path: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onChange: (shared: boolean) => void;
    toggleClose: () => void;
  }

  let { path, xfetch, notifications, onChange, toggleClose }: Props = $props();

  let token = $state('');
  let loaded = $state(false);
  let saving = $state(false);
  // whether the link covers the pages below the page too
  let subpages = $state(false);

  const link = $derived(token ? `${window.location.origin}${appRoutes.sharedWikiPage}/${token}` : '');

  function change(method: 'POST' | 'DELETE') {
    saving = true;
    xfetch(path, method === 'POST' ? { method, body: { subpages } } : { method })
      .then(res => res.json())
      .then(result => {
        token = method === 'POST' ? result.data.token : '';
        if (method === 'DELETE') {
          subpages = false;
        }
        onChange(method === 'POST');
        if (method === 'DELETE') {
          notifications.success($LL.wikiShareStopped());
        }
      })
      .catch(error =>
        notifications.danger(shareError(error?.[1]?.status)),
      )
      .finally(() => (saving = false));
  }

  function shareError(status?: number) {
    if (status === 403) {
      return $LL.wikiShareSubscription();
    }

    return status === 409 ? $LL.wikiShareRestricted() : $LL.wikiShareError();
  }

  function copy() {
    navigator.clipboard
      .writeText(link)
      .then(() => notifications.success($LL.wikiShareCopied()))
      .catch(() => notifications.danger($LL.wikiShareError()));
  }

  onMount(() => {
    xfetch(path)
      .then(res => res.json())
      .then(result => {
        token = result.data.token;
        subpages = !!result.data.subpages;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.wikiShareError()));
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.wikiShare()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200">
    <h2 class="text-xl font-semibold">{$LL.wikiShare()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiShareHint()}</p>

    {#if loaded}
      <fieldset class="space-y-2" data-testid="wiki-share-scope">
        <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiShareScope()}</legend>
        <label class="flex items-center gap-2">
          <input type="radio" name="wikiShareScope" checked={!subpages} onchange={() => (subpages = false)} />
          {$LL.wikiShareScopePage()}
        </label>
        <label class="flex items-center gap-2">
          <input type="radio" name="wikiShareScope" checked={subpages} onchange={() => (subpages = true)} />
          {$LL.wikiShareScopeSubpages()}
        </label>
        {#if subpages}
          <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiShareSubpagesHint()}</p>
        {/if}
      </fieldset>
      {#if link}
        <div>
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiShareLink">
            {$LL.wikiShareLink()}
          </label>
          <TextInput
            id="wikiShareLink"
            value={link}
            readonly
            onfocus={(e: FocusEvent) => (e.target as HTMLInputElement).select()}
          />
        </div>
        <div class="flex flex-wrap justify-between gap-2">
          <SolidButton onClick={copy}>{$LL.wikiShareCopy()}</SolidButton>
          <div class="flex flex-wrap gap-2">
            <HollowButton onClick={() => change('POST')} disabled={saving}>{$LL.wikiShareNew()}</HollowButton>
            <HollowButton onClick={() => change('DELETE')} disabled={saving} color="red">
              {$LL.wikiShareStop()}
            </HollowButton>
          </div>
        </div>
      {:else}
        <SolidButton onClick={() => change('POST')} disabled={saving}>{$LL.wikiShareCreate()}</SolidButton>
      {/if}
    {/if}
  </div>
</Modal>
