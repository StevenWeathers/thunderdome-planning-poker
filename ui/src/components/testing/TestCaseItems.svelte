<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { openItem } from '../workitem/itemModal';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TestLinkedItem } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
    caseId: string;
    readOnly?: boolean;
  }

  let { xfetch, notifications, projectPrefix, projectId, caseId, readOnly = false }: Props = $props();

  let items = $state<TestLinkedItem[]>([]);
  let query = $state('');
  let results = $state<TestLinkedItem[]>([]);
  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  const base = $derived(`${projectPrefix}/test-cases/${caseId}/items`);
  const offered = $derived(results.filter(result => !items.some(item => item.id === result.id)));

  const failed = () => notifications.danger($LL.testLinkError());

  function load() {
    xfetch(base)
      .then(res => res.json())
      .then(result => (items = result.data))
      .catch(failed);
  }

  function search() {
    const current = ++request;
    const term = query.trim();
    if (!term) {
      results = [];
      return;
    }
    xfetch(`${projectPrefix}/items?${new URLSearchParams({ search: term, limit: '20' })}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          results = result.data;
        }
      })
      .catch(failed);
  }

  function handleInput(event: Event) {
    query = (event.target as HTMLInputElement).value;
    clearTimeout(timer);
    timer = setTimeout(search, 200);
  }

  function link(item: TestLinkedItem) {
    xfetch(base, { method: 'POST', body: { itemId: item.id } })
      .then(() => {
        query = '';
        results = [];
        load();
      })
      .catch(failed);
  }

  function unlink(item: TestLinkedItem) {
    xfetch(`${base}/${item.id}`, { method: 'DELETE' }).then(load).catch(failed);
  }

  onMount(load);
  onDestroy(() => clearTimeout(timer));
</script>

<section class="mt-8" aria-labelledby="test-case-items" data-testid="test-case-items">
  <h2 id="test-case-items" class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
    {$LL.testLinkedItems()}
  </h2>

  {#if items.length}
    <ul class="mb-2 rounded-lg bg-white px-4 shadow dark:bg-gray-800">
      {#each items as item (item.id)}
        <li class="flex items-center gap-3 py-2" data-testid="test-linked-item">
          <a
            class="min-w-0 flex-1 break-words text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.projects}/{projectId}/items/{item.id}"
            onclick={event => {
              event.preventDefault();
              event.stopPropagation();
              openItem({ projectId, itemId: item.id });
            }}
          >
            <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
            {item.title}
          </a>
          {#if !readOnly}
            <button
              type="button"
              class="rounded p-1 text-gray-500 hover:text-red-700 dark:hover:text-red-300"
              aria-label={$LL.testUnlink({ name: item.title })}
              onclick={() => unlink(item)}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {:else}
    <p class="mb-2 text-gray-600 dark:text-gray-400">{$LL.testLinkedItemsNone()}</p>
  {/if}

  {#if !readOnly}
    <TextInput
      value={query}
      oninput={handleInput}
      aria-label={$LL.workItemLinkItem()}
      placeholder={$LL.workItemLinkSearch()}
      autocomplete="off"
    />
    {#if offered.length}
      <ul class="mt-1 max-h-60 overflow-y-auto rounded-lg border border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-800 dark:text-white">
        {#each offered as item (item.id)}
          <li>
            <button
              type="button"
              class="w-full break-words px-3 py-2 text-start hover:bg-indigo-100 dark:hover:bg-indigo-900"
              data-testid="test-item-option"
              onclick={() => link(item)}
            >
              <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
              {item.title}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</section>
