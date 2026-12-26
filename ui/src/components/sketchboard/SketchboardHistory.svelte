<script lang="ts">
  // who changed a board and when, with the board as each entry left it, which can be gone back to
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SketchboardThumbnail from './SketchboardThumbnail.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardHistoryEntry } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the board */
    path: string;
    canRestore?: boolean;
    onRestored: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, path, canRestore = false, onRestored, onClose }: Props = $props();

  let entries = $state.raw<SketchboardHistoryEntry[] | null>(null);
  let shown = $state.raw<SketchboardHistoryEntry | null>(null);
  let restoring = $state(false);

  const json = (url: string) => xfetch(url).then(res => res.json());
  const failed = () => notifications.danger($LL.sketchboardLoadError());

  onMount(() => {
    json(`${path}/history`)
      .then(result => (entries = result.data))
      .catch(failed);
  });

  // only the answer to the latest request is shown
  let asked = 0;
  function view(id: string) {
    const ask = ++asked;
    json(`${path}/history/${id}`)
      .then(result => ask === asked && (shown = result.data))
      .catch(failed);
  }

  function restore(id: string) {
    restoring = true;
    xfetch(`${path}/history/${id}/restore`, { method: 'POST' })
      .then(onRestored)
      .catch(() => notifications.danger($LL.sketchboardSaveError()))
      .finally(() => (restoring = false));
  }

  function summary({ kind, changes }: SketchboardHistoryEntry) {
    if (kind === 'created') return $LL.sketchHistoryCreated();
    const parts = [
      changes.added && $LL.sketchHistoryAdded({ count: changes.added }),
      changes.removed && $LL.sketchHistoryRemoved({ count: changes.removed }),
      changes.changed && $LL.sketchHistoryChanged({ count: changes.changed }),
      changes.moved && $LL.sketchHistoryMoved({ count: changes.moved }),
      changes.background && $LL.sketchHistoryBackground(),
    ].filter(Boolean);
    const what = parts.join(', ');

    return kind === 'restored' ? [$LL.sketchHistoryRestored(), what].filter(Boolean).join(': ') : what;
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.sketchHistory()} widthClasses="md:w-2/3">
  <div class="pt-8 text-gray-800 dark:text-gray-200" data-testid="sketchboard-history-panel">
    <h2 class="mb-3 text-xl font-semibold">{$LL.sketchHistory()}</h2>
    {#if entries && !entries.length}
      <p>{$LL.sketchHistoryNone()}</p>
    {/if}
    {#if shown?.content}
      <figure class="mb-3 rounded border border-gray-300 dark:border-gray-600" data-testid="sketchboard-history-image">
        <SketchboardThumbnail
          {xfetch}
          {path}
          background={shown.content.background}
          elements={shown.content.elements}
          label={summary(shown)}
          class="h-64"
        />
      </figure>
    {/if}
    <ul class="max-h-72 space-y-2 overflow-y-auto">
      {#each entries ?? [] as entry, index (entry.id)}
        <li
          class="flex flex-wrap items-center justify-between gap-2 rounded p-2 {shown?.id === entry.id
            ? 'bg-indigo-50 dark:bg-gray-700'
            : ''}"
          data-testid="sketchboard-history-entry"
        >
          <div class="min-w-0 break-words">
            <div class="font-semibold">{summary(entry)}</div>
            <div class="text-sm text-gray-600 dark:text-gray-400">
              {#if entry.createdBy}{entry.createdBy} ·{/if}
              <time datetime={entry.updatedAt}>{new Date(entry.updatedAt).toLocaleString()}</time>
            </div>
          </div>
          <div class="flex gap-2">
            <HollowButton onClick={() => view(entry.id)} testid="sketchboard-history-view">
              {$LL.sketchView()}
            </HollowButton>
            <!-- the newest is what is drawn now -->
            {#if canRestore && index > 0}
              <SolidButton onClick={() => restore(entry.id)} disabled={restoring} testid="sketchboard-history-restore">
                {$LL.sketchRestore()}
              </SolidButton>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  </div>
</Modal>
