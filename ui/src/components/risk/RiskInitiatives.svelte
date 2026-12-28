<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { initiativeHref } from '../initiative/initiativeScope';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RiskInitiative, RiskInitiatives } from '../../types/risk';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the risk */
    prefix: string;
    readOnly?: boolean;
  }

  let { xfetch, notifications, prefix, readOnly = false }: Props = $props();

  let links = $state.raw<RiskInitiatives | null>(null);
  let search = $state('');
  let candidates = $state.raw<RiskInitiative[] | null>(null);
  // only the answer to the latest search is used
  let searches = 0;
  let loads = 0;
  const canLink = $derived(!readOnly && !!links?.canLink);

  const failed = () => notifications.danger($LL.linkedRiskError());

  function load() {
    const current = ++loads;

    xfetch(`${prefix}/initiatives`)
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

    xfetch(`${prefix}/initiative-candidates?search=${encodeURIComponent(search.trim())}`)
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

  function link(initiative: RiskInitiative) {
    xfetch(`${prefix}/initiatives`, { method: 'POST', body: { initiativeId: initiative.id } })
      .then(() => {
        candidates = candidates?.filter(c => c.id !== initiative.id) ?? null;
        load();
      })
      .catch(failed);
  }

  function unlink(initiative: RiskInitiative) {
    xfetch(`${prefix}/initiatives/${initiative.id}`, { method: 'DELETE' }).then(load).catch(failed);
  }

  onMount(load);
</script>

{#if links}
  <section data-testid="risk-initiatives">
    <h3 class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">{$LL.riskInitiatives()}</h3>
    {#if links.items.length === 0 && links.hiddenCount === 0}
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.riskInitiativesNone()}</p>
    {/if}
    <ul>
      {#each links.items as initiative (initiative.id)}
        <li class="flex items-center justify-between gap-2 py-1">
          <a
            class="min-w-0 break-words text-blue-700 hover:underline dark:text-blue-300"
            href={initiativeHref(initiative)}
            dir="auto"
          >
            {initiative.title}
          </a>
          {#if canLink}
            <button
              type="button"
              class="text-gray-500 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
              aria-label={$LL.linkedRiskRemove({ title: initiative.title })}
              onclick={() => unlink(initiative)}
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </li>
      {/each}
    </ul>
    {#if links.hiddenCount > 0}
      <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.riskInitiativesHidden({ count: links.hiddenCount })}</p>
    {/if}

    {#if canLink && !candidates}
      <HollowButton onClick={find} testid="risk-initiative-add">{$LL.riskInitiativeAdd()}</HollowButton>
    {:else if canLink}
      <form class="mt-2 flex gap-2" onsubmit={onSearch}>
        <TextInput
          bind:value={search}
          id="riskInitiativeSearch"
          name="riskInitiativeSearch"
          aria-label={$LL.search()}
        />
        <HollowButton type="submit">{$LL.search()}</HollowButton>
      </form>
      {#if candidates && candidates.length === 0}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.riskInitiativeCandidatesNone()}</p>
      {/if}
      <ul class="max-h-48 overflow-y-auto">
        {#each candidates ?? [] as candidate (candidate.id)}
          <li>
            <button
              type="button"
              class="w-full rounded px-2 py-1 text-start hover:bg-gray-100 dark:hover:bg-gray-700"
              data-testid="risk-initiative-candidate"
              onclick={() => link(candidate)}
            >
              {candidate.title}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
