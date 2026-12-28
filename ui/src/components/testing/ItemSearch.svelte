<script lang="ts">
  import { onDestroy } from 'svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TestLinkedItem } from '../../types/testing';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    label: string;
    /** the IDs of items already linked, which aren't offered */
    linked: string[];
    onSelect: (item: TestLinkedItem) => void;
  }

  let { xfetch, notifications, projectPrefix, label, linked, onSelect }: Props = $props();

  let query = $state('');
  let results = $state<TestLinkedItem[]>([]);
  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  const offered = $derived(results.filter(result => !linked.includes(result.id)));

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
      .catch(() => notifications.danger($LL.testLinkError()));
  }

  function handleInput(event: Event) {
    query = (event.target as HTMLInputElement).value;
    clearTimeout(timer);
    timer = setTimeout(search, 200);
  }

  function select(item: TestLinkedItem) {
    query = '';
    results = [];
    onSelect(item);
  }

  onDestroy(() => clearTimeout(timer));
</script>

<div>
  <TextInput value={query} oninput={handleInput} aria-label={label} placeholder={label} autocomplete="off" />
  {#if offered.length}
    <ul
      class="mt-1 max-h-60 overflow-y-auto rounded-lg border border-gray-300 bg-white dark:border-gray-600 dark:bg-gray-800 dark:text-white"
    >
      {#each offered as item (item.id)}
        <li>
          <button
            type="button"
            class="w-full break-words px-3 py-2 text-start hover:bg-indigo-100 dark:hover:bg-indigo-900"
            data-testid="test-item-option"
            onclick={() => select(item)}
          >
            <span class="me-1 font-mono text-sm" dir="ltr">{item.itemKey}</span>
            {item.title}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>
