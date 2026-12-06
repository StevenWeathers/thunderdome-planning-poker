<script lang="ts">
  import { onMount, untrack } from 'svelte';

  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { eventDetail, eventPhrase } from './historyEvents';
  import { StoryboardHistoryPageSize, StoryboardMaxSnapshots, StoryboardSnapshotNameMaxLength } from './storyLimits';
  import type { StoryboardArchivedStory, StoryboardEvent, StoryboardSnapshot } from '../../types/storyboard';

  interface Props {
    storyboardId: string;
    isFacilitator: boolean;
    /** changes when stories are archived, restored or deleted, so the lists are read again */
    archiveVersion: number;
    xfetch: any;
    notifications: any;
    sendSocketEvent: (event: string, data: string) => void;
    closeModal: () => void;
  }

  let { storyboardId, isFacilitator, archiveVersion, xfetch, notifications, sendSocketEvent, closeModal }: Props =
    $props();

  type Tab = 'activity' | 'snapshots' | 'archive';
  let tab: Tab = $state('activity');

  let events: StoryboardEvent[] = $state([]);
  let moreEvents = $state(false);
  let loadingEvents = $state(false);
  let snapshots: StoryboardSnapshot[] = $state([]);
  let archive: StoryboardArchivedStory[] = $state([]);
  let snapshotName = $state('');
  let saving = $state(false);
  let restoreSnapshot: StoryboardSnapshot | null = $state(null);
  let deleteStory: StoryboardArchivedStory | null = $state(null);

  const api = $derived(`/api/storyboards/${storyboardId}`);
  const atLimit = $derived(snapshots.length >= StoryboardMaxSnapshots);

  async function loadEvents(more = false) {
    loadingEvents = true;
    try {
      const res = await xfetch(`${api}/history?limit=${StoryboardHistoryPageSize}&offset=${more ? events.length : 0}`);
      const result = await res.json();
      const page: StoryboardEvent[] = result.data ?? [];
      events = more ? [...events, ...page] : page;
      moreEvents = page.length === StoryboardHistoryPageSize;
    } catch {
      notifications.danger($LL.storyboardHistoryFailed());
    } finally {
      loadingEvents = false;
    }
  }

  async function loadArchive() {
    try {
      const res = await xfetch(`${api}/archive`);
      archive = (await res.json()).data ?? [];
    } catch {
      notifications.danger($LL.storyboardHistoryFailed());
    }
  }

  async function loadSnapshots() {
    if (!isFacilitator) {
      return;
    }
    try {
      const res = await xfetch(`${api}/snapshots`);
      snapshots = (await res.json()).data ?? [];
    } catch {
      notifications.danger($LL.storyboardHistoryFailed());
    }
  }

  onMount(() => {
    loadEvents();
    loadArchive();
    loadSnapshots();
  });

  // someone archived, restored or deleted a story
  let seenVersion = untrack(() => archiveVersion);
  $effect(() => {
    if (archiveVersion !== seenVersion) {
      seenVersion = archiveVersion;
      loadArchive();
      loadEvents();
    }
  });

  async function saveSnapshot(event: Event) {
    event.preventDefault();
    const name = snapshotName.trim();
    if (name === '' || atLimit || saving) {
      return;
    }
    saving = true;
    try {
      await xfetch(`${api}/snapshots`, { method: 'POST', body: { name } });
      snapshotName = '';
      notifications.success($LL.storyboardSnapshotSaved());
      await Promise.all([loadSnapshots(), loadEvents()]);
    } catch (error: any) {
      notifications.danger(
        error?.[1]?.status === 409 ? $LL.storyboardSnapshotLimitReached() : $LL.storyboardSnapshotSaveFailed(),
      );
    } finally {
      saving = false;
    }
  }

  async function removeSnapshot(snapshot: StoryboardSnapshot) {
    try {
      await xfetch(`${api}/snapshots/${snapshot.id}`, { method: 'DELETE' });
      await loadSnapshots();
    } catch {
      notifications.danger($LL.storyboardSnapshotDeleteFailed());
    }
  }

  async function confirmRestore() {
    const snapshot = restoreSnapshot;
    restoreSnapshot = null;
    if (!snapshot) {
      return;
    }
    try {
      await xfetch(`${api}/snapshots/${snapshot.id}/restore`, { method: 'POST' });
      notifications.success($LL.storyboardSnapshotRestored({ name: snapshot.name }));
      closeModal();
    } catch {
      notifications.danger($LL.storyboardSnapshotRestoreFailed());
    }
  }

  const restoreStory = (story: StoryboardArchivedStory) =>
    sendSocketEvent('restore_stories', JSON.stringify({ storyIds: [story.id] }));

  function confirmDeleteStory() {
    if (deleteStory) {
      sendSocketEvent('delete_story', deleteStory.id);
    }
    deleteStory = null;
  }

  const storyLabel = (name: string) => name || $LL.storyboardEventUntitled();

  // what the person did, as a sentence the name of the story or goal fills in
  function describe(event: StoryboardEvent): string {
    const phrase = eventPhrase(event.type, event.detail);
    const subject =
      phrase.count > 1
        ? $LL.storyboardEventStories({ count: phrase.count })
        : event.type.endsWith('_goal') || event.type.includes('column') || event.type.startsWith('snapshot_')
          ? event.subject
          : storyLabel(event.subject);
    const text = ($LL as any)[phrase.key]({ subject });
    const detail = eventDetail(event.type, event.detail);

    return detail ? `${text} (${detail})` : text;
  }

  const time = (value: string) => new Date(value).toLocaleString();

  const tabs = $derived([
    { id: 'activity' as Tab, label: $LL.storyboardActivity() },
    ...(isFacilitator ? [{ id: 'snapshots' as Tab, label: $LL.storyboardSnapshots() }] : []),
    { id: 'archive' as Tab, label: `${$LL.storyboardArchive()} (${archive.length})` },
  ]);

  const tabClasses = (active: boolean) =>
    `px-3 py-1.5 rounded-md text-sm font-semibold transition-colors ${
      active
        ? 'bg-indigo-600 text-white dark:bg-yellow-400 dark:text-gray-900'
        : 'text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600'
    }`;
  const rowClasses = 'flex items-center justify-between gap-3 py-2 border-b border-gray-200 dark:border-gray-700';
  const smallButton =
    'rounded border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 px-2 py-1 text-sm font-semibold text-gray-800 dark:text-gray-100 hover:bg-gray-100 dark:hover:bg-gray-600';
</script>

<Modal {closeModal} widthClasses="w-full md:w-2/3 max-w-3xl" ariaLabel={$LL.storyboardHistory()}>
  <div class="pt-6" data-testid="history-modal">
    <h2 class="mb-4 text-2xl font-semibold leading-tight text-gray-900 dark:text-gray-200">
      {$LL.storyboardHistory()}
    </h2>

    <div
      class="mb-4 flex items-center gap-1 w-fit bg-white dark:bg-gray-700 border border-gray-300 dark:border-gray-600 rounded-lg p-1"
      role="tablist"
      aria-label={$LL.storyboardHistory()}
    >
      {#each tabs as entry (entry.id)}
        <button
          type="button"
          role="tab"
          aria-selected={tab === entry.id}
          class={tabClasses(tab === entry.id)}
          onclick={() => (tab = entry.id)}
          data-testid="history-tab-{entry.id}"
        >
          {entry.label}
        </button>
      {/each}
    </div>

    {#if tab === 'activity'}
      <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardActivityHelp()}</p>
      {#if events.length === 0 && !loadingEvents}
        <p class="text-gray-700 dark:text-gray-300" data-testid="history-empty">{$LL.storyboardActivityEmpty()}</p>
      {/if}
      <ul class="max-h-96 overflow-y-auto" data-testid="history-events">
        {#each events as event (event.id)}
          <li class={rowClasses} data-testid="history-event">
            <span class="text-gray-800 dark:text-gray-200 break-words min-w-0">
              <strong>{event.userName || $LL.storyboardEventSomeone()}</strong>
              {describe(event)}
            </span>
            <time class="shrink-0 text-xs text-gray-600 dark:text-gray-400" datetime={event.createdAt}>
              {time(event.createdAt)}
            </time>
          </li>
        {/each}
      </ul>
      {#if moreEvents}
        <div class="mt-3">
          <button type="button" class={smallButton} onclick={() => loadEvents(true)} data-testid="history-more">
            {$LL.storyboardActivityMore()}
          </button>
        </div>
      {/if}
    {:else if tab === 'snapshots' && isFacilitator}
      <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">
        {$LL.storyboardSnapshotsHelp({ max: StoryboardMaxSnapshots })}
      </p>
      <form class="mb-4 flex items-end gap-2" onsubmit={saveSnapshot} data-testid="snapshot-form">
        <div class="grow">
          <label class="block mb-1 font-bold text-gray-700 dark:text-gray-300" for="snapshotName">
            {$LL.storyboardSnapshotName()}
          </label>
          <TextInput
            id="snapshotName"
            name="snapshotName"
            bind:value={snapshotName}
            maxlength={StoryboardSnapshotNameMaxLength}
            placeholder={$LL.storyboardSnapshotNamePlaceholder()}
            disabled={atLimit}
            data-testid="snapshot-name"
          />
        </div>
        <SolidButton type="submit" disabled={atLimit || saving || snapshotName.trim() === ''} testid="snapshot-save">
          {$LL.storyboardSnapshotSave()}
        </SolidButton>
      </form>
      {#if atLimit}
        <p class="mb-3 text-sm text-red-600 dark:text-red-400" data-testid="snapshot-limit">
          {$LL.storyboardSnapshotLimitReached()}
        </p>
      {/if}
      {#if snapshots.length === 0}
        <p class="text-gray-700 dark:text-gray-300">{$LL.storyboardSnapshotsEmpty()}</p>
      {/if}
      <ul class="max-h-80 overflow-y-auto" data-testid="snapshot-list">
        {#each snapshots as snapshot (snapshot.id)}
          <li class={rowClasses} data-testid="snapshot">
            <div class="min-w-0">
              <div class="font-semibold text-gray-900 dark:text-gray-100 break-words">{snapshot.name}</div>
              <div class="text-xs text-gray-600 dark:text-gray-400">
                {time(snapshot.createdAt)}
                {#if snapshot.createdByName}· {snapshot.createdByName}{/if}
                · {$LL.storyboardSnapshotSize({ goals: snapshot.goals, stories: snapshot.stories })}
              </div>
            </div>
            <div class="shrink-0 flex gap-2">
              <button
                type="button"
                class={smallButton}
                onclick={() => (restoreSnapshot = snapshot)}
                data-testid="snapshot-restore"
              >
                {$LL.storyboardSnapshotRestore()}
              </button>
              <button
                type="button"
                class={smallButton}
                onclick={() => removeSnapshot(snapshot)}
                data-testid="snapshot-delete"
              >
                {$LL.delete()}
              </button>
            </div>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">{$LL.storyboardArchiveHelp()}</p>
      {#if archive.length === 0}
        <p class="text-gray-700 dark:text-gray-300" data-testid="archive-empty">{$LL.storyboardArchiveEmpty()}</p>
      {/if}
      <ul class="max-h-96 overflow-y-auto" data-testid="archive-list">
        {#each archive as story (story.id)}
          <li class={rowClasses} data-testid="archived-story">
            <div class="min-w-0">
              <div class="font-semibold text-gray-900 dark:text-gray-100 break-words">{storyLabel(story.name)}</div>
              <div class="text-xs text-gray-600 dark:text-gray-400">
                {story.goalName} › {story.columnName}
                · {time(story.archivedAt)}
                {#if story.archivedByName}· {story.archivedByName}{/if}
              </div>
            </div>
            <div class="shrink-0 flex gap-2">
              <button type="button" class={smallButton} onclick={() => restoreStory(story)} data-testid="archive-restore">
                {$LL.storyboardRestoreStory()}
              </button>
              <button
                type="button"
                class={smallButton}
                onclick={() => (deleteStory = story)}
                data-testid="archive-delete"
              >
                {$LL.storyboardDeleteForever()}
              </button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</Modal>

{#if restoreSnapshot}
  <DeleteConfirmation
    confirmText={$LL.storyboardSnapshotRestoreConfirm({ name: restoreSnapshot.name })}
    confirmBtnText={$LL.storyboardSnapshotRestore()}
    permanent={false}
    ariaLabel={$LL.storyboardSnapshotRestore()}
    handleDelete={confirmRestore}
    toggleDelete={() => (restoreSnapshot = null)}
  />
{/if}

{#if deleteStory}
  <DeleteConfirmation
    confirmText={$LL.storyboardDeleteForeverConfirm({ name: storyLabel(deleteStory.name) })}
    confirmBtnText={$LL.storyboardDeleteForever()}
    handleDelete={confirmDeleteStory}
    toggleDelete={() => (deleteStory = null)}
  />
{/if}
