<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RoadmapItem } from '../../types/roadmap';

  interface Props {
    /** the API path of the roadmap */
    roadmapPrefix: string;
    toggleClose: () => void;
    handleAdded: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { roadmapPrefix, toggleClose, handleAdded, xfetch, notifications }: Props = $props();

  let search = $state('');
  let found = $state<RoadmapItem[]>([]);
  let loaded = $state(false);
  // kept across searches, so several can be gathered: "item:ID" or "release:ID"
  let selected = $state<string[]>([]);
  let saving = $state(false);
  // a slower, older search must not replace a newer one
  let request = 0;

  const choice = (candidate: RoadmapItem) =>
    candidate.kind === 'release' ? `release:${candidate.releaseId}` : `item:${candidate.itemId}`;

  function getCandidates() {
    const current = ++request;
    const query = new URLSearchParams({ q: search.trim() });

    xfetch(`${roadmapPrefix}/candidates?${query}`)
      .then(res => res.json())
      .then(result => {
        if (current === request) {
          found = result.data;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.roadmapItemsAddError());
      });
  }

  function handleSearch(event: Event) {
    event.preventDefault();
    getCandidates();
  }

  async function add() {
    saving = true;
    let failure = '';

    // one at a time, so one that can't be added doesn't stop the others
    for (const value of $state.snapshot(selected)) {
      const [kind, id] = value.split(':');
      try {
        await xfetch(`${roadmapPrefix}/items`, {
          method: 'POST',
          body: kind === 'release' ? { releaseId: id } : { itemId: id },
        });
      } catch (error) {
        failure = (await apiErrorCode(error)) || 'ERROR';
        if (failure === 'ROADMAP_FULL') {
          break;
        }
      }
    }

    if (failure === '') {
      notifications.success($LL.roadmapItemsAdded());
    } else if (failure === 'ROADMAP_FULL') {
      notifications.danger($LL.roadmapFull());
    } else if (failure === 'ROADMAP_ITEM_INVALID') {
      notifications.danger($LL.roadmapItemInvalid());
    } else {
      notifications.danger($LL.roadmapItemsAddError());
    }
    handleAdded();
  }

  onMount(getCandidates);
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.roadmapAddItems()} widthClasses="md:w-2/3">
  <div class="space-y-3 text-gray-800 dark:text-gray-200">
    <form role="search" onsubmit={handleSearch}>
      <TextInput
        bind:value={search}
        type="search"
        aria-label={$LL.roadmapAddSearch()}
        placeholder={$LL.roadmapAddSearch()}
        maxlength={100}
      />
    </form>

    <ul class="max-h-80 space-y-1 overflow-y-auto">
      {#each found as candidate (choice(candidate))}
        <li>
          <label class="flex items-start gap-2 py-1">
            <input type="checkbox" class="mt-1" value={choice(candidate)} bind:group={selected} />
            <span class="min-w-0 break-words">
              {#if candidate.kind === 'release'}
                <span class="me-1 rounded bg-violet-100 px-1.5 text-xs font-semibold text-violet-800 dark:bg-violet-900 dark:text-violet-200">
                  {$LL.roadmapKindRelease()}
                </span>
              {:else}
                <span class="me-1 font-mono text-sm" dir="ltr">{candidate.itemKey}</span>
              {/if}
              {candidate.title}
              <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{candidate.projectName}</span>
            </span>
          </label>
        </li>
      {/each}
    </ul>
    {#if loaded && found.length === 0}
      <p role="status">{$LL.roadmapCandidatesNone()}</p>
    {/if}

    <div class="text-right">
      <SolidButton onClick={add} disabled={saving || selected.length === 0} testid="roadmap-add-selected">
        {$LL.roadmapAddSelected({ count: selected.length })}
      </SolidButton>
    </div>
  </div>
</Modal>
