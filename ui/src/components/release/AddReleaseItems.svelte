<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    releaseId: string;
    projectPrefix: string;
    toggleClose: () => void;
    handleAdded: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { releaseId, projectPrefix, toggleClose, handleAdded, xfetch, notifications }: Props = $props();

  const LIMIT = 100;

  let search = $state('');
  let found = $state<WorkItem[]>([]);
  let total = $state(0);
  let loaded = $state(false);
  // kept across searches, so several can be gathered
  let selected = $state<string[]>([]);
  let includeChildren = $state(true);
  let saving = $state(false);
  // a slower, older search must not replace a newer one
  let request = 0;

  const items = $derived(found.filter(item => item.releaseId !== releaseId));

  function getItems() {
    const current = ++request;
    const query = new URLSearchParams({ limit: String(LIMIT), search: search.trim() });

    xfetch(`${projectPrefix}/items?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          found = result.data;
          total = result.meta.count;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemsError());
      });
  }

  function handleSearch(event: Event) {
    event.preventDefault();
    getItems();
  }

  function add() {
    saving = true;

    xfetch(`${projectPrefix}/item-release`, {
      method: 'PUT',
      body: { itemIds: $state.snapshot(selected), releaseId, includeChildren },
    })
      .then(() => {
        notifications.success($LL.releaseItemsUpdated());
        handleAdded();
      })
      .catch(async error => {
        saving = false;
        // one of those chosen may be in a released release
        const forbidden = (await apiErrorCode(error)) === 'RELEASE_REMOVE_FORBIDDEN';
        notifications.danger(forbidden ? $LL.releaseRemoveForbidden() : $LL.releaseItemsError());
      });
  }

  onMount(getItems);
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.releaseAddItems()} widthClasses="md:w-2/3">
  <div class="space-y-3 text-gray-800 dark:text-gray-200">
    <form role="search" onsubmit={handleSearch}>
      <TextInput
        bind:value={search}
        type="search"
        aria-label={$LL.workItemSearch()}
        placeholder={$LL.workItemSearch()}
        maxlength={255}
      />
    </form>

    <ul class="max-h-80 space-y-1 overflow-y-auto">
      {#each items as item (item.id)}
        <li>
          <label class="flex items-start gap-2 py-1">
            <input type="checkbox" class="mt-1" value={item.id} bind:group={selected} />
            <span class="min-w-0 break-words">
              <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
              {item.title}
              {#if item.releaseName}
                <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{item.releaseName}</span>
              {/if}
            </span>
          </label>
        </li>
      {/each}
    </ul>
    {#if loaded && items.length === 0}
      <p role="status">{$LL.workItemsNoneMatch()}</p>
    {:else if total > LIMIT}
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.releaseAddMore({ count: LIMIT })}</p>
    {/if}

    <label class="flex items-center gap-2">
      <input type="checkbox" bind:checked={includeChildren} />
      {$LL.releaseAddInclude()}
    </label>

    <div class="text-right">
      <SolidButton onClick={add} disabled={saving || selected.length === 0} testid="release-add-selected">
        {$LL.releaseAddSelected({ count: selected.length })}
      </SolidButton>
    </div>
  </div>
</Modal>
