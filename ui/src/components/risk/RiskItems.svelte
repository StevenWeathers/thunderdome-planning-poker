<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskItem, RiskItems } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the risk */
    prefix: string;
    readOnly?: boolean;
  }

  let { xfetch, notifications, prefix, readOnly = false }: Props = $props();

  let links = $state.raw<RiskItems | null>(null);
  let adding = $state(false);
  let search = $state('');
  let candidates = $state.raw<RiskItem[] | null>(null);
  // only the answer to the latest search is used
  let searches = 0;
  let loads = 0;
  const canLink = $derived(!readOnly && !!links?.canLink);

  const failed = () => notifications.danger($LL.riskItemError());

  function load() {
    const current = ++loads;

    xfetch(`${prefix}/items`)
      .then(res => res.json())
      .then(result => {
        if (current === loads) {
          links = result.data;
        }
      })
      .catch(failed);
  }

  function find() {
    const current = ++searches;

    xfetch(`${prefix}/item-candidates?q=${encodeURIComponent(search.trim())}`)
      .then(res => res.json())
      .then(result => {
        if (current === searches) {
          candidates = result.data;
        }
      })
      .catch(failed);
  }

  function onSearch(event: Event) {
    event.preventDefault();
    find();
  }

  function openPicker() {
    adding = true;
    search = '';
    candidates = null;
    find();
  }

  function link(item: RiskItem) {
    xfetch(`${prefix}/items`, { method: 'POST', body: { itemId: item.id } })
      .then(() => {
        candidates = candidates?.filter(c => c.id !== item.id) ?? null;
        load();
      })
      .catch(failed);
  }

  function unlink(item: RiskItem) {
    xfetch(`${prefix}/items/${item.id}`, { method: 'DELETE' }).then(load).catch(failed);
  }

  onMount(load);
</script>

{#if links}
  <section data-testid="risk-items">
    <h3 class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.riskItems()}</h3>
    {#if links.items.length === 0 && links.hiddenCount === 0}
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.riskItemsNone()}</p>
    {/if}
    <ul>
      {#each links.items as item (item.id)}
        <li class="flex items-center justify-between gap-2 py-1">
          <a
            class="min-w-0 break-words text-blue-700 hover:underline dark:text-blue-300"
            href={`${appRoutes.projects}/${item.projectId}/items/${item.id}`}
            dir="auto"
          >
            {item.key}
            {item.title}
          </a>
          {#if canLink}
            <button
              type="button"
              class="text-gray-500 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
              aria-label={$LL.riskItemUnlink({ key: item.key })}
              onclick={() => unlink(item)}
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
    {#if links.hiddenCount > 0}
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.riskItemsHidden({ count: links.hiddenCount })}</p>
    {/if}

    {#if canLink && !adding}
      <HollowButton onClick={openPicker} testid="risk-item-add">{$LL.riskItemAdd()}</HollowButton>
    {:else if canLink}
      <form class="mt-2 flex gap-2" onsubmit={onSearch}>
        <TextInput bind:value={search} id="riskItemSearch" name="riskItemSearch" aria-label={$LL.search()} />
        <HollowButton type="submit">{$LL.search()}</HollowButton>
      </form>
      {#if candidates && candidates.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.riskItemCandidatesNone()}</p>
      {/if}
      <ul class="max-h-48 overflow-y-auto">
        {#each candidates ?? [] as candidate (candidate.id)}
          <li>
            <button
              type="button"
              class="w-full rounded px-2 py-1 text-start hover:bg-gray-100 dark:hover:bg-gray-700"
              data-testid="risk-item-candidate"
              onclick={() => link(candidate)}
            >
              {candidate.key}
              {candidate.title} <span class="text-sm text-gray-500 dark:text-gray-400">{candidate.project}</span>
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
