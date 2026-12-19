<script lang="ts">
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import { untrack } from 'svelte';
  import { CircleParking, ChevronDown, ChevronUp, History, Pencil, Trash2 } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import CheckinWorkItemList from './CheckinWorkItemList.svelte';
  import ParkingLotItemForm from './ParkingLotItemForm.svelte';
  import { parkingLotSeverities, parkingLotTitleMax, severityClasses, severityLabel } from './parkingLotView';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { TeamUser } from '../../types/team';
  import type { ParkingLotItem, ParkingLotSeverity } from '../../types/parkinglot';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API address of the team, which its parking lot is under */
    teamPrefix: string;
    /** the team's people, who an item can be assigned to */
    members: TeamUser[];
    currentUserId: string;
    isAdmin: boolean;
    /** viewers see the parking lot and can't change it */
    readOnly?: boolean;
    /** changes when the parking lot did elsewhere, as told by the team's live connection */
    version?: number;
    /** opens the check-in an item was raised from, by its day */
    onOpenCheckin?: (date: string, checkinId: string) => void;
  }

  let {
    xfetch,
    notifications,
    teamPrefix,
    members,
    currentUserId,
    isAdmin,
    readOnly = false,
    version = 0,
    onOpenCheckin = () => {},
  }: Props = $props();

  // the most of the history shown at once
  const historyPage = 20;

  let expanded = $state(true);
  let items = $state<ParkingLotItem[]>([]);
  let history = $state<ParkingLotItem[]>([]);
  let historyTotal = $state(0);
  let showHistory = $state(false);
  let loaded = $state(false);

  let newTitle = $state('');
  let newSeverity = $state<ParkingLotSeverity>('medium');
  let newOwner = $state('');

  let editing = $state<ParkingLotItem | null>(null);
  let deleting = $state<ParkingLotItem | null>(null);
  let closing = $state<{ item: ParkingLotItem; status: 'resolved' | 'dropped' } | null>(null);
  let resolution = $state('');
  let expandedItems = $state<Record<string, boolean>>({});

  const canChange = (item: ParkingLotItem) =>
    !readOnly &&
    (isAdmin || item.reporter?.id === currentUserId || item.owner?.id === currentUserId);

  function loadOpen() {
    return xfetch(`${teamPrefix}/parking-lot`)
      .then(res => res.json())
      .then(result => {
        items = result.data;
        loaded = true;
      })
      .catch(() => notifications.danger($LL.parkingLotLoadError()));
  }

  // the history is read from its start, as many as were shown already
  function loadHistory(count: number = historyPage) {
    return xfetch(`${teamPrefix}/parking-lot?status=history&limit=${Math.min(count, 100)}&offset=0`)
      .then(res => res.json())
      .then(result => {
        history = result.data;
        historyTotal = result.meta.count;
      })
      .catch(() => notifications.danger($LL.parkingLotLoadError()));
  }

  function loadMoreHistory() {
    xfetch(`${teamPrefix}/parking-lot?status=history&limit=${historyPage}&offset=${history.length}`)
      .then(res => res.json())
      .then(result => {
        history = [...history, ...result.data];
        historyTotal = result.meta.count;
      })
      .catch(() => notifications.danger($LL.parkingLotLoadError()));
  }

  function reload() {
    loadOpen();
    if (showHistory) {
      loadHistory(Math.max(history.length, historyPage));
    }
  }

  // reads again when the parking lot changed elsewhere, and once when shown
  $effect(() => {
    void version;
    untrack(reload);
  });

  function toggleHistory() {
    showHistory = !showHistory;
    if (showHistory) {
      loadHistory();
    }
  }

  function add(event: Event) {
    event.preventDefault();
    const title = newTitle.trim();
    if (!title) {
      return;
    }
    const severity = newSeverity;
    const ownerId = newOwner;
    // cleared at once, so what is typed for the next topic while this one is sent isn't lost
    newTitle = '';
    newSeverity = 'medium';
    newOwner = '';

    xfetch(`${teamPrefix}/parking-lot`, { method: 'POST', body: { title, severity, ownerId } })
      .then(res => res.json())
      .then(reload)
      .catch(() => {
        notifications.danger($LL.parkingLotSaveError());
        if (!newTitle) {
          newTitle = title;
          newSeverity = severity;
          newOwner = ownerId;
        }
      });
  }

  // a change of an item sends it whole, as the API takes the whole of what can be changed
  function change(item: ParkingLotItem, patch: { severity?: ParkingLotSeverity; ownerId?: string }) {
    xfetch(`${teamPrefix}/parking-lot/${item.id}`, {
      method: 'PUT',
      body: {
        title: item.title,
        description: item.description,
        severity: patch.severity ?? item.severity,
        ownerId: patch.ownerId ?? item.owner?.id ?? '',
      },
    })
      .then(res => res.json())
      .then(reload)
      .catch(() => {
        notifications.danger($LL.parkingLotSaveError());
        // puts the choice back to what is stored
        reload();
      });
  }

  function setStatus(item: ParkingLotItem, status: 'open' | 'resolved' | 'dropped', note: string = '') {
    return xfetch(`${teamPrefix}/parking-lot/${item.id}/status`, {
      method: 'PUT',
      body: { status, resolution: note },
    })
      .then(res => res.json())
      .then(reload)
      .catch(() => notifications.danger($LL.parkingLotSaveError()));
  }

  function confirmClose(event: Event) {
    event.preventDefault();
    if (!closing) {
      return;
    }
    const { item, status } = closing;
    const note = resolution;
    closing = null;
    resolution = '';
    setStatus(item, status, note);
  }

  function remove() {
    if (!deleting) {
      return;
    }
    const item = deleting;
    deleting = null;

    xfetch(`${teamPrefix}/parking-lot/${item.id}`, { method: 'DELETE' })
      .then(res => res.json())
      .then(reload)
      .catch(() => notifications.danger($LL.parkingLotSaveError()));
  }

  function dateOf(timestamp: string | null): string {
    return timestamp ? new Date(timestamp).toLocaleDateString() : '';
  }

  function checkinDateLabel(date: string): string {
    const [year, month, day] = date.split('-').map(Number);

    return new Date(year, month - 1, day).toLocaleDateString();
  }

  const openCount = $derived(items.length);
</script>

<section
  class="mb-5 rounded-2xl border border-slate-200 bg-white shadow-sm dark:border-gray-700 dark:bg-gray-800/90"
  aria-labelledby="parking-lot-heading"
  data-testid="parking-lot"
>
  <div class="flex flex-wrap items-center gap-2 px-3 py-2 sm:px-4">
    <button
      type="button"
      class="flex min-w-0 flex-1 items-center gap-2 text-start focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500"
      aria-expanded={expanded}
      aria-controls="parking-lot-body"
      data-testid="parking-lot-toggle"
      onclick={() => (expanded = !expanded)}
    >
      <CircleParking class="h-5 w-5 shrink-0 text-indigo-500 dark:text-indigo-300" aria-hidden="true" />
      <h2 id="parking-lot-heading" class="text-xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.parkingLot()}
      </h2>
      <span
        class="rounded-full bg-indigo-50 px-2 py-0.5 text-xs font-bold text-indigo-700 ring-1 ring-indigo-200 dark:bg-indigo-400/15 dark:text-indigo-200 dark:ring-indigo-300/35"
        data-testid="parking-lot-count"
      >
        {$LL.parkingLotOpenCount({ count: openCount })}
      </span>
      {#if expanded}
        <ChevronUp class="ms-auto h-4 w-4 text-gray-500 dark:text-gray-300" aria-hidden="true" />
      {:else}
        <ChevronDown class="ms-auto h-4 w-4 text-gray-500 dark:text-gray-300" aria-hidden="true" />
      {/if}
    </button>
  </div>

  {#if expanded}
    <div id="parking-lot-body" class="space-y-3 border-t border-slate-200 px-3 py-3 dark:border-gray-700 sm:px-4">
      <p class="text-sm text-gray-600 dark:text-gray-300">{$LL.parkingLotIntro()}</p>

      {#if !readOnly && !showHistory}
        <form class="flex flex-wrap items-end gap-2" onsubmit={add} data-testid="parking-lot-add-form">
          <div class="min-w-48 flex-1">
            <label class="sr-only" for="parking-lot-new-title">{$LL.parkingLotTitleLabel()}</label>
            <TextInput
              id="parking-lot-new-title"
              bind:value={newTitle}
              placeholder={$LL.parkingLotTitlePlaceholder()}
              maxlength={parkingLotTitleMax}
              autocomplete="off"
              data-testid="parking-lot-new-title"
            />
          </div>
          <div class="w-36">
            <label class="sr-only" for="parking-lot-new-severity">{$LL.parkingLotSeverity()}</label>
            <SelectInput bind:value={newSeverity} id="parking-lot-new-severity">
              {#each parkingLotSeverities as severity (severity)}
                <option value={severity}>{severityLabel($LL, severity)}</option>
              {/each}
            </SelectInput>
          </div>
          <div class="w-44">
            <label class="sr-only" for="parking-lot-new-owner">{$LL.parkingLotOwner()}</label>
            <SelectInput bind:value={newOwner} id="parking-lot-new-owner">
              <option value="">{$LL.parkingLotNoOwner()}</option>
              {#each members as member (member.id)}
                <option value={member.id}>{member.name}</option>
              {/each}
            </SelectInput>
          </div>
          <SolidButton type="submit" testid="parking-lot-add" disabled={!newTitle.trim()}>
            {$LL.parkingLotAdd()}
          </SolidButton>
        </form>
      {/if}

      {#if !showHistory}
        {#if loaded && items.length === 0}
          <p class="py-2 text-sm text-gray-600 dark:text-gray-300" data-testid="parking-lot-empty">
            {$LL.parkingLotEmpty()}
          </p>
        {/if}

        <ul class="space-y-2">
          {#each items as item (item.id)}
            {@const editable = canChange(item)}
            <li
              class="rounded-xl border border-slate-200 bg-slate-50/80 p-3 dark:border-slate-700/70 dark:bg-slate-900/30"
              data-testid="parking-lot-item"
            >
              <div class="flex flex-wrap items-start gap-3">
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <span
                      class="rounded-full border px-2 py-0.5 text-xs font-bold uppercase tracking-wide {severityClasses[
                        item.severity
                      ]}"
                      data-testid="parking-lot-severity-badge"
                    >
                      {severityLabel($LL, item.severity)}
                    </span>
                    <h3
                      class="min-w-0 break-words text-base font-semibold text-gray-900 dark:text-white"
                      dir="auto"
                      data-testid="parking-lot-item-title"
                    >
                      {item.title}
                    </h3>
                  </div>
                  <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-gray-600 dark:text-gray-300">
                    <span data-testid="parking-lot-days">{$LL.parkingLotDaysParked({ days: item.daysParked })}</span>
                    <span class="inline-flex items-center gap-1">
                      {#if item.reporter}
                        <UserAvatar
                          width={16}
                          warriorId={item.reporter.id}
                          avatar={item.reporter.avatar}
                          gravatarHash={item.reporter.gravatarHash}
                          userName={item.reporter.name}
                          pictureUrl={item.reporter.pictureUrl}
                          options={{ class: 'h-4 w-4 rounded-full' }}
                        />
                        {$LL.parkingLotReporter({ name: item.reporter.name })}
                        {#if item.reporter.disabled}
                          <DisabledBadge />
                        {/if}
                      {:else}
                        {$LL.parkingLotReporterGone()}
                      {/if}
                    </span>
                    {#if item.checkinId && item.checkinDate}
                      <button
                        type="button"
                        class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
                        data-testid="parking-lot-checkin-link"
                        onclick={() => onOpenCheckin(item.checkinDate!, item.checkinId!)}
                      >
                        {$LL.parkingLotFromCheckin({ date: checkinDateLabel(item.checkinDate) })}
                      </button>
                    {/if}
                  </div>
                  {#if item.workItem}
                    <CheckinWorkItemList
                      workItems={[{ field: 'blockers', item: item.workItem }]}
                      field="blockers"
                    />
                  {/if}
                  {#if item.description}
                    <button
                      type="button"
                      class="text-xs font-semibold text-blue-600 hover:underline dark:text-sky-400"
                      aria-expanded={expandedItems[item.id] ?? false}
                      onclick={() => (expandedItems = { ...expandedItems, [item.id]: !expandedItems[item.id] })}
                    >
                      {$LL.description()}
                    </button>
                    {#if expandedItems[item.id]}
                      <div
                        class="unreset text-sm leading-relaxed text-gray-800 dark:text-gray-200"
                        data-testid="parking-lot-item-description"
                      >
                        {@html item.description}
                      </div>
                    {/if}
                  {/if}
                </div>

                <div class="flex flex-wrap items-center gap-2">
                  {#if editable}
                    <div class="w-32">
                      <SelectInput
                        value={item.severity}
                        aria-label={`${$LL.parkingLotSeverity()}: ${item.title}`}
                        data-testid="parking-lot-severity"
                        onchange={(event: Event) =>
                          change(item, { severity: (event.currentTarget as HTMLSelectElement).value as ParkingLotSeverity })}
                      >
                        {#each parkingLotSeverities as severity (severity)}
                          <option value={severity}>{severityLabel($LL, severity)}</option>
                        {/each}
                      </SelectInput>
                    </div>
                    <div class="w-40">
                      <SelectInput
                        value={item.owner?.id ?? ''}
                        aria-label={`${$LL.parkingLotOwner()}: ${item.title}`}
                        data-testid="parking-lot-owner"
                        onchange={(event: Event) =>
                          change(item, { ownerId: (event.currentTarget as HTMLSelectElement).value })}
                      >
                        <option value="">{$LL.parkingLotNoOwner()}</option>
                        {#if item.owner && !members.some(member => member.id === item.owner?.id)}
                          <option value={item.owner.id}>
                            {item.owner.disabled ? `${item.owner.name} (${$LL.memberDisabled()})` : item.owner.name}
                          </option>
                        {/if}
                        {#each members as member (member.id)}
                          <option value={member.id}>{member.name}</option>
                        {/each}
                      </SelectInput>
                    </div>
                  {:else if item.owner}
                    <span class="inline-flex items-center gap-1 text-sm text-gray-800 dark:text-gray-200">
                      <UserAvatar
                        width={20}
                        warriorId={item.owner.id}
                        avatar={item.owner.avatar}
                        gravatarHash={item.owner.gravatarHash}
                        userName={item.owner.name}
                        pictureUrl={item.owner.pictureUrl}
                        options={{ class: 'h-5 w-5 rounded-full' }}
                      />
                      {item.owner.name}
                      {#if item.owner.disabled}
                        <DisabledBadge />
                      {/if}
                    </span>
                  {/if}
                </div>
              </div>

              {#if editable}
                <div class="mt-2 flex flex-wrap items-center gap-2">
                  <HollowButton
                    color="green"
                    size="small"
                    testid="parking-lot-resolve"
                    onClick={() => (closing = { item, status: 'resolved' })}
                  >
                    {$LL.parkingLotResolve()}
                  </HollowButton>
                  <HollowButton
                    color="blue"
                    size="small"
                    testid="parking-lot-drop"
                    onClick={() => (closing = { item, status: 'dropped' })}
                  >
                    {$LL.parkingLotDrop()}
                  </HollowButton>
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 rounded px-2 py-1 text-sm text-gray-700 hover:bg-slate-200 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-gray-200 dark:hover:bg-gray-700"
                    data-testid="parking-lot-edit"
                    onclick={() => (editing = item)}
                  >
                    <Pencil class="h-4 w-4" aria-hidden="true" />
                    {$LL.edit()}
                  </button>
                  {#if isAdmin}
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded px-2 py-1 text-sm text-red-600 hover:bg-red-50 focus-visible:outline focus-visible:outline-2 focus-visible:outline-red-500 dark:text-red-400 dark:hover:bg-red-900/20"
                      data-testid="parking-lot-delete"
                      onclick={() => (deleting = item)}
                    >
                      <Trash2 class="h-4 w-4" aria-hidden="true" />
                      {$LL.delete()}
                    </button>
                  {/if}
                </div>
              {/if}
            </li>
          {/each}
        </ul>
      {:else}
        {#if history.length === 0}
          <p class="py-2 text-sm text-gray-600 dark:text-gray-300" data-testid="parking-lot-history-empty">
            {$LL.parkingLotHistoryEmpty()}
          </p>
        {/if}
        <ul class="space-y-2" data-testid="parking-lot-history">
          {#each history as item (item.id)}
            <li
              class="rounded-xl border border-slate-200 bg-slate-50/80 p-3 dark:border-slate-700/70 dark:bg-slate-900/30"
              data-testid="parking-lot-history-item"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span
                  class="rounded-full border px-2 py-0.5 text-xs font-bold uppercase tracking-wide {severityClasses[
                    item.severity
                  ]}"
                >
                  {severityLabel($LL, item.severity)}
                </span>
                <h3 class="min-w-0 break-words text-base font-semibold text-gray-900 dark:text-white" dir="auto">
                  {item.title}
                </h3>
              </div>
              <p class="mt-1 text-xs text-gray-600 dark:text-gray-300">
                {#if item.status === 'dropped'}
                  {$LL.parkingLotDroppedBy({ name: item.resolvedBy?.name ?? '', date: dateOf(item.resolvedDate) })}
                {:else}
                  {$LL.parkingLotResolvedBy({ name: item.resolvedBy?.name ?? '', date: dateOf(item.resolvedDate) })}
                {/if}
              </p>
              {#if item.resolution}
                <p class="mt-1 whitespace-pre-wrap text-sm text-gray-800 dark:text-gray-200" dir="auto">
                  {item.resolution}
                </p>
              {/if}
              {#if canChange(item)}
                <div class="mt-2 flex flex-wrap gap-2">
                  <HollowButton
                    color="blue"
                    size="small"
                    testid="parking-lot-reopen"
                    onClick={() => setStatus(item, 'open')}
                  >
                    {$LL.parkingLotReopen()}
                  </HollowButton>
                  {#if isAdmin}
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded px-2 py-1 text-sm text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-900/20"
                      data-testid="parking-lot-delete"
                      onclick={() => (deleting = item)}
                    >
                      <Trash2 class="h-4 w-4" aria-hidden="true" />
                      {$LL.delete()}
                    </button>
                  {/if}
                </div>
              {/if}
            </li>
          {/each}
        </ul>
        {#if history.length < historyTotal}
          <div class="text-center">
            <HollowButton color="blue" size="small" testid="parking-lot-load-more" onClick={loadMoreHistory}>
              {$LL.parkingLotLoadMore()}
            </HollowButton>
          </div>
        {/if}
      {/if}

      <div>
        <button
          type="button"
          class="inline-flex items-center gap-1.5 text-sm font-semibold text-blue-600 hover:underline dark:text-sky-400"
          aria-pressed={showHistory}
          data-testid="parking-lot-history-toggle"
          onclick={toggleHistory}
        >
          <History class="h-4 w-4" aria-hidden="true" />
          {showHistory ? $LL.parkingLotBack() : $LL.parkingLotHistory()}
        </button>
      </div>
    </div>
  {/if}
</section>

{#if closing}
  <Modal
    closeModal={() => {
      closing = null;
      resolution = '';
    }}
    ariaLabel={closing.status === 'dropped' ? $LL.parkingLotDropHeading() : $LL.parkingLotResolveHeading()}
  >
    <form onsubmit={confirmClose} class="space-y-4" data-testid="parking-lot-close-form">
      <h2 class="text-xl font-semibold font-rajdhani uppercase dark:text-white">
        {closing.status === 'dropped' ? $LL.parkingLotDropHeading() : $LL.parkingLotResolveHeading()}
      </h2>
      <p class="font-semibold text-gray-800 dark:text-gray-200" dir="auto">{closing.item.title}</p>
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="parking-lot-resolution">
          {$LL.parkingLotResolution()}
        </label>
        <textarea
          id="parking-lot-resolution"
          bind:value={resolution}
          rows="3"
          maxlength="2000"
          placeholder={$LL.parkingLotResolutionPlaceholder()}
          class="block w-full rounded border border-gray-300 px-3 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400"
          data-testid="parking-lot-resolution"
        ></textarea>
      </div>
      <div class="text-end">
        <SolidButton type="submit" testid="parking-lot-close-confirm">
          {closing.status === 'dropped' ? $LL.parkingLotDrop() : $LL.parkingLotResolve()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if editing}
  <ParkingLotItemForm
    item={editing}
    {members}
    userId={currentUserId}
    {teamPrefix}
    {xfetch}
    {notifications}
    onClose={() => (editing = null)}
    onSaved={() => {
      editing = null;
      reload();
    }}
  />
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={remove}
    confirmText={$LL.parkingLotDeleteConfirm()}
    confirmBtnText={$LL.delete()}
  />
{/if}
