<script lang="ts">
  import { untrack } from 'svelte';
  import { ExternalLink, X } from '@lucide/svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from './itemLookups';
  import { formatAge } from '../../dateUtils';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemWebLink } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads the web links again */
    version?: string;
    /** an archived item's web links stay as they are */
    readOnly?: boolean;
    /** after a web link is added or removed */
    onChange?: () => void;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '', readOnly = false, onChange = () => {} }: Props =
    $props();

  // the most web links an item has, as the server holds it to
  const maxLinks = 50;

  let links = $state<ItemWebLink[]>([]);
  let loaded = $state(false);
  let adding = $state(false);
  let address = $state('');
  let title = $state('');
  let saving = $state(false);
  let addressInput = $state<{ focus: () => void }>();
  // only the answer to the latest request is used
  let latest = 0;

  const base = $derived(`${projectPrefix}/items/${itemId}/web-links`);

  function load() {
    const request = ++latest;

    xfetch(base)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          links = result.data;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemWebLinkLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  const messages: Record<string, () => string> = {
    WEB_LINK_INVALID: () => $LL.workItemWebLinkInvalid(),
    WEB_LINK_EXISTS: () => $LL.workItemWebLinkExists(),
    WEB_LINK_LIMIT_REACHED: () => $LL.workItemWebLinkLimit({ max: maxLinks }),
    ITEM_ARCHIVED: () => $LL.workItemArchivedNotice(),
  };

  function start() {
    adding = !adding;
    if (adding) {
      // after the form is shown
      queueMicrotask(() => addressInput?.focus());
    }
  }

  function add(event: SubmitEvent) {
    event.preventDefault();
    if (saving || readOnly) {
      return;
    }
    saving = true;

    xfetch(base, { method: 'POST', body: { url: address.trim(), title: title.trim() } })
      .then(() => {
        address = '';
        title = '';
        adding = false;
        notifications.success($LL.workItemWebLinkAdded());
        onChange();
        load();
      })
      .catch(async error => {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemWebLinkAddError());
      })
      .finally(() => (saving = false));
  }

  function remove(link: ItemWebLink) {
    xfetch(`${base}/${link.id}`, { method: 'DELETE' })
      .then(() => {
        notifications.success($LL.workItemWebLinkRemoved());
        onChange();
        load();
      })
      .catch(async error => {
        const message = messages[await apiErrorCode(error)];
        notifications.danger(message ? message() : $LL.workItemWebLinkRemoveError());
        load();
      });
  }
</script>

{#if loaded && (!readOnly || links.length)}
  <section class="mt-8" aria-labelledby="item-web-links" data-testid="item-web-links">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="item-web-links" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.workItemWebLinks()}
      </h2>
      {#if !readOnly}
        <HollowButton onClick={start} testid="item-add-web-link">
          {adding ? $LL.cancel() : $LL.workItemWebLinkAdd()}
        </HollowButton>
      {/if}
    </div>

    {#if adding && !readOnly}
      <form class="mb-3 grid gap-2 sm:grid-cols-[1fr_1fr_auto] sm:items-end" onsubmit={add}>
        <div>
          <label for="item-web-link-url" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
            {$LL.workItemWebLinkUrl()}
          </label>
          <TextInput
            bind:this={addressInput}
            bind:value={address}
            id="item-web-link-url"
            type="url"
            dir="ltr"
            required
            maxlength={2000}
            placeholder={$LL.workItemWebLinkUrlPlaceholder()}
          />
        </div>
        <div>
          <label for="item-web-link-title" class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
            {$LL.workItemWebLinkTitle()}
          </label>
          <TextInput bind:value={title} id="item-web-link-title" dir="auto" maxlength={200} />
        </div>
        <SolidButton type="submit" disabled={saving || address.trim() === ''} testid="item-save-web-link">
          {$LL.workItemWebLinkAdd()}
        </SolidButton>
      </form>
    {/if}

    {#if links.length}
      <ul class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
        {#each links as link (link.id)}
          <li class="flex items-center gap-3 py-2" data-testid="item-web-link">
            <ExternalLink class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
            <div class="min-w-0 flex-1 break-words">
              <!-- a new tab that can't reach this page, and doesn't tell the site where it was followed from. A target keeps the app's router and the item dialog from taking the click. -->
              <a
                class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                href={link.url}
                target="_blank"
                rel="noopener noreferrer nofollow"
                dir="auto"
              >
                {link.title}
              </a>
              <div class="text-sm text-gray-500 dark:text-gray-400">
                <span class="break-all" dir="ltr">{link.url}</span>
                {#if link.createdBy}
                  <span aria-hidden="true">·</span>
                  <span>{link.createdBy.name}</span>
                {/if}
                <span aria-hidden="true">·</span>
                <time datetime={link.createdAt} title={new Date(link.createdAt).toLocaleString()}>
                  {formatAge(link.createdAt, $locale)}
                </time>
              </div>
            </div>
            {#if !readOnly}
              {@const label = $LL.workItemWebLinkRemove({ title: link.title })}
              <button
                type="button"
                class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                aria-label={label}
                title={label}
                onclick={() => remove(link)}
              >
                <X class="h-4 w-4" aria-hidden="true" />
              </button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
