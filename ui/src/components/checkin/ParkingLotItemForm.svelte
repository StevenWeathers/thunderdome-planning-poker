<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { Lock, SquareKanban, X } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import { AppConfig } from '../../config';
  import { parkingLotSeverities, parkingLotTitleMax, severityLabel } from './parkingLotView';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { FoundItem } from '../../types/workitem';
  import type { TeamUser } from '../../types/team';
  import type { ParkingLotItem, ParkingLotSeverity } from '../../types/parkinglot';

  interface Props {
    item: ParkingLotItem;
    /** the people it can be assigned to */
    members: TeamUser[];
    userId: string;
    teamPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onClose: () => void;
    onSaved: () => void;
  }

  let { item, members, userId, teamPrefix, xfetch, notifications, onClose, onSaved }: Props = $props();

  let title = $state(untrack(() => item.title));
  let description = $state(untrack(() => item.description));
  let severity = $state<ParkingLotSeverity>(untrack(() => item.severity));
  let ownerId = $state(untrack(() => item.owner?.id ?? ''));
  // the work item chosen, which is only sent on when it is changed: one the person can't open stays as it is
  let workItem = $state<{ id: string; itemKey: string; title: string } | null>(
    untrack(() =>
      item.workItem && !item.workItem.restricted
        ? { id: item.workItem.id, itemKey: item.workItem.itemKey, title: item.workItem.title }
        : null,
    ),
  );
  let workItemChanged = $state(false);
  const restrictedKey = $derived(item.workItem?.restricted && !workItemChanged ? item.workItem.itemKey : '');

  let query = $state('');
  let results = $state<FoundItem[]>([]);
  let searched = $state(false);
  let timer: ReturnType<typeof setTimeout> | undefined;
  // only the answer to the latest request is used
  let latest = 0;
  let saving = $state(false);
  let focusInput: any;

  const minSearch = 2;

  function search() {
    const text = query.trim();
    const request = ++latest;
    if (text.length < minSearch) {
      results = [];
      searched = false;
      return;
    }

    xfetch(`/api/users/${userId}/item-search?q=${encodeURIComponent(text)}&limit=8`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          results = result.data ?? [];
          searched = true;
        }
      })
      .catch(() => {
        if (request === latest) {
          results = [];
          searched = true;
        }
      });
  }

  function handleSearchInput() {
    clearTimeout(timer);
    timer = setTimeout(search, 250);
  }

  // Enter picks nothing here, and must not submit the form
  function handleSearchKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
    }
  }

  function choose(found: FoundItem) {
    workItem = { id: found.id, itemKey: found.itemKey, title: found.title };
    workItemChanged = true;
    query = '';
    results = [];
    searched = false;
  }

  function unlink() {
    workItem = null;
    workItemChanged = true;
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    if (saving || !title.trim()) {
      return;
    }
    saving = true;

    const body: Record<string, string> = {
      title: title.trim(),
      description,
      ownerId,
      severity,
    };
    if (workItemChanged) {
      body.workItemId = workItem?.id ?? '';
    }

    xfetch(`${teamPrefix}/parking-lot/${item.id}`, { method: 'PUT', body })
      .then(res => res.json())
      .then(() => {
        notifications.success($LL.parkingLotSaved());
        onSaved();
      })
      .catch(() => {
        saving = false;
        notifications.danger($LL.parkingLotSaveError());
      });
  }

  onMount(() => focusInput?.focus());
  onDestroy(() => clearTimeout(timer));
</script>

<Modal closeModal={onClose} ariaLabel={$LL.parkingLotEditHeading()} widthClasses="md:w-2/3 lg:w-1/2">
  <form onsubmit={onSubmit} class="space-y-4" data-testid="parking-lot-form">
    <h2 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.parkingLotEditHeading()}</h2>

    <div>
      <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="parking-lot-title">
        {$LL.parkingLotTitleLabel()}
      </label>
      <TextInput
        bind:value={title}
        bind:this={focusInput}
        id="parking-lot-title"
        name="parkingLotTitle"
        maxlength={parkingLotTitleMax}
        autocomplete="off"
        required
      />
    </div>

    <div>
      <div class="mb-2 block font-bold text-gray-700 dark:text-gray-400" id="parking-lot-description-label">
        {$LL.description()}
      </div>
      <RichTextEditor
        content={item.description}
        label={$LL.description()}
        id="parking-lot-description"
        onChange={(html: string) => (description = html)}
      />
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="parking-lot-severity">
          {$LL.parkingLotSeverity()}
        </label>
        <SelectInput bind:value={severity} id="parking-lot-severity" name="parkingLotSeverity">
          {#each parkingLotSeverities as option (option)}
            <option value={option}>{severityLabel($LL, option)}</option>
          {/each}
        </SelectInput>
      </div>
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="parking-lot-owner">
          {$LL.parkingLotOwner()}
        </label>
        <SelectInput bind:value={ownerId} id="parking-lot-owner" name="parkingLotOwner">
          <option value="">{$LL.parkingLotNoOwner()}</option>
          {#each members as member (member.id)}
            <option value={member.id}>{member.name}</option>
          {/each}
        </SelectInput>
      </div>
    </div>

    {#if AppConfig.FeatureProject}
      <div class="space-y-2" data-testid="parking-lot-work-item">
        <label
          for="parking-lot-work-item-search"
          class="flex items-center gap-1.5 text-sm font-bold text-gray-700 dark:text-gray-400"
        >
          <SquareKanban class="h-4 w-4" aria-hidden="true" />
          {$LL.parkingLotWorkItem()}
        </label>

        {#if workItem}
          <div
            class="inline-flex max-w-full items-center gap-1.5 rounded-lg border border-slate-300 bg-slate-50 px-2 py-1 text-sm text-slate-800 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-100"
          >
            <span class="min-w-0 truncate" dir="auto" title={workItem.title}>
              <span class="me-1 font-mono font-semibold" dir="ltr">{workItem.itemKey}</span>{workItem.title}
            </span>
            <button
              type="button"
              class="rounded p-0.5 text-slate-500 hover:bg-slate-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-slate-600 dark:hover:text-red-300"
              aria-label={$LL.parkingLotWorkItemRemove({ key: workItem.itemKey })}
              onclick={unlink}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          </div>
        {:else if restrictedKey}
          <div
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-300 bg-slate-50 px-2 py-1 text-sm text-slate-800 dark:border-slate-600 dark:bg-slate-700 dark:text-slate-100"
            title={$LL.sessionWorkItemRestricted()}
          >
            <span class="font-mono" dir="ltr">{restrictedKey}</span>
            <Lock class="h-3.5 w-3.5" aria-hidden="true" />
            <span class="sr-only">{$LL.sessionWorkItemRestricted()}</span>
            <button
              type="button"
              class="rounded p-0.5 text-slate-500 hover:bg-slate-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-slate-600 dark:hover:text-red-300"
              aria-label={$LL.parkingLotWorkItemRemove({ key: restrictedKey })}
              onclick={unlink}
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          </div>
        {/if}

        {#if !workItem && !restrictedKey}
          <TextInput
            id="parking-lot-work-item-search"
            bind:value={query}
            type="search"
            autocomplete="off"
            placeholder={$LL.parkingLotWorkItemSearch()}
            oninput={handleSearchInput}
            onkeydown={handleSearchKeydown}
          />
          {#if query.trim().length >= minSearch && searched}
            <ul
              class="max-h-56 overflow-y-auto rounded-lg border border-slate-200 bg-white text-slate-800 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-100"
              data-testid="parking-lot-work-item-results"
            >
              {#each results as found (found.id)}
                <li>
                  <button
                    type="button"
                    class="flex w-full flex-wrap items-center gap-x-2 gap-y-0.5 px-3 py-2 text-start text-sm hover:bg-slate-100 focus-visible:bg-slate-100 focus-visible:outline-none dark:hover:bg-slate-700 dark:focus-visible:bg-slate-700"
                    onclick={() => choose(found)}
                    data-testid="parking-lot-work-item-result"
                  >
                    <span class="font-mono font-semibold" dir="ltr">{found.itemKey}</span>
                    <span class="min-w-0 flex-1 truncate" dir="auto">{found.title}</span>
                    <span class="text-xs text-slate-600 dark:text-slate-300">{found.projectName}</span>
                  </button>
                </li>
              {:else}
                <li class="px-3 py-2 text-sm text-slate-600 dark:text-slate-300">{$LL.checkinWorkItemNoResults()}</li>
              {/each}
            </ul>
          {/if}
        {/if}
      </div>
    {/if}

    <div class="text-end">
      <SolidButton type="submit" testid="parking-lot-save" disabled={saving || !title.trim()}>
        {$LL.save()}
      </SolidButton>
    </div>
  </form>
</Modal>
