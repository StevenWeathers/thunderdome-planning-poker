<script lang="ts">
  import { onMount } from 'svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiTrashedPage } from '../../types/wiki';

  interface Props {
    /** the API of the trash, such as .../wiki/trash */
    trashPath: string;
    /** admins may restore pages others made, and delete for good */
    isAdmin: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    onRestored: (pageId: string) => void;
  }

  let { trashPath, isAdmin, xfetch, notifications, onRestored }: Props = $props();

  let pages = $state<WikiTrashedPage[] | null>(null);
  let purging = $state<WikiTrashedPage | null>(null);

  function load() {
    xfetch(trashPath)
      .then(res => res.json())
      .then(result => (pages = result.data))
      .catch(() => notifications.danger($LL.wikiLoadError()));
  }

  function restore(page: WikiTrashedPage) {
    xfetch(`${trashPath}/${page.id}/restore`, { method: 'POST' })
      .then(() => onRestored(page.id))
      .catch(error => {
        notifications.danger(error?.[1]?.status === 403 ? $LL.wikiRestoreForbidden() : $LL.wikiRestoreError());
        load();
      });
  }

  function purge() {
    const page = purging;
    purging = null;
    xfetch(`${trashPath}/${page?.id}`, { method: 'DELETE' })
      .catch(() => notifications.danger($LL.wikiDeleteError()))
      .finally(load);
  }

  onMount(load);
</script>

<section data-testid="wiki-trash" aria-label={$LL.wikiTrash()}>
  <h2 class="mb-3 text-2xl font-semibold dark:text-white">{$LL.wikiTrash()}</h2>
  {#if pages && !pages.length}
    <p class="text-gray-500 dark:text-gray-400">{$LL.wikiTrashEmpty()}</p>
  {/if}
  <ul class="divide-y divide-gray-300 dark:divide-gray-700">
    {#each pages ?? [] as page (page.id)}
      <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="wiki-trashed">
        <div class="min-w-0">
          <div class="break-words font-semibold">
            {page.title}
            {#if page.pages > 1}
              <span class="ms-2 text-sm font-normal">{$LL.wikiTrashPages({ count: page.pages })}</span>
            {/if}
          </div>
          <div class="text-sm text-gray-500 dark:text-gray-400">
            {$LL.wikiDeletedBy({ name: page.deletedByName || '?', date: new Date(page.deletedAt).toLocaleString() })}
          </div>
        </div>
        <div class="flex gap-1">
          {#if isAdmin || page.createdById === $user.id}
            <HollowButton onClick={() => restore(page)} testid="wiki-restore">{$LL.wikiRestore()}</HollowButton>
          {/if}
          {#if isAdmin}
            <HollowButton color="red" onClick={() => (purging = page)} testid="wiki-purge">
              {$LL.wikiPurge()}
            </HollowButton>
          {/if}
        </div>
      </li>
    {/each}
  </ul>
</section>

{#if purging}
  <DeleteConfirmation
    toggleDelete={() => (purging = null)}
    handleDelete={purge}
    confirmText={$LL.wikiPurgeConfirm()}
    confirmBtnText={$LL.wikiPurge()}
  />
{/if}
