<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { diagramImage } from './diagramImage';
  import { withImages } from './diagramImages';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramHistoryEntry } from '../../types/diagram';

  // Who changed a diagram and when, with the drawing as each entry left it, which can be gone back to
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    diagramPath: string;
    canRestore?: boolean;
    onRestored: () => void;
    onClose: () => void;
  }

  let { xfetch, notifications, diagramPath, canRestore = false, onRestored, onClose }: Props = $props();

  let entries = $state.raw<DiagramHistoryEntry[] | null>(null);
  let shown = $state.raw<DiagramHistoryEntry | null>(null);
  let restoring = $state(false);

  const json = (path: string) => xfetch(path).then(res => res.json());
  const failed = () => notifications.danger($LL.diagramLoadError());

  onMount(() => {
    json(`${diagramPath}/history`)
      .then(result => (entries = result.data))
      .catch(failed);
  });

  // only the answer to the latest request is shown
  let asked = 0;
  function view(id: string) {
    const ask = ++asked;
    json(`${diagramPath}/history/${id}`)
      .then(result => ask === asked && (shown = result.data))
      .catch(failed);
  }

  function restore(id: string) {
    restoring = true;
    xfetch(`${diagramPath}/history/${id}/restore`, { method: 'POST' })
      .then(onRestored)
      .catch(() => notifications.danger($LL.diagramSaveError()))
      .finally(() => (restoring = false));
  }

  function summary({ kind, changes }: DiagramHistoryEntry) {
    if (kind === 'created') return $LL.diagramHistoryCreated();
    if (kind === 'baseline') return $LL.diagramHistoryBaseline();
    const parts = [
      changes.added && $LL.diagramHistoryAdded({ count: changes.added }),
      changes.removed && $LL.diagramHistoryRemoved({ count: changes.removed }),
      changes.changed && $LL.diagramHistoryChanged({ count: changes.changed }),
      changes.moved && $LL.diagramHistoryMoved({ count: changes.moved }),
      changes.renamed && $LL.diagramHistoryRenamed(),
      changes.canvas && $LL.diagramHistoryCanvas(),
    ].filter(Boolean);
    // shapes stacked in another order are none of these
    const what = parts.join(', ') || $LL.diagramHistoryArranged();

    return kind === 'restored' ? `${$LL.diagramHistoryRestored()}: ${what}` : what;
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramHistory()} widthClasses="md:w-2/3">
  <div class="pt-8 text-gray-800 dark:text-gray-200" data-testid="diagram-history-panel">
    {#if entries && !entries.length}
      <p>{$LL.diagramHistoryNone()}</p>
    {/if}
    {#if shown?.data}
      {#await withImages(diagramPath.split('/diagrams/')[0], shown.data) then drawing}
        <figure class="mb-3 rounded border border-gray-300 bg-white p-2 dark:border-gray-600">
          <img
            class="mx-auto max-h-64 max-w-full"
            src={diagramImage(drawing).src}
            alt={shown.name}
            data-testid="diagram-history-image"
          />
        </figure>
      {/await}
    {/if}
    <ul class="max-h-72 space-y-2 overflow-y-auto">
      {#each entries ?? [] as entry, index (entry.id)}
        <li
          class="flex flex-wrap items-center justify-between gap-2 rounded p-2 {shown?.id === entry.id
            ? 'bg-indigo-50 dark:bg-gray-700'
            : ''}"
          data-testid="diagram-history-entry"
        >
          <div class="min-w-0 break-words">
            <div class="font-semibold">{summary(entry)}</div>
            <div class="text-sm text-gray-600 dark:text-gray-400">
              {#if entry.createdBy}{entry.createdBy} ·{/if}
              <time datetime={entry.updatedAt}>{new Date(entry.updatedAt).toLocaleString()}</time>
            </div>
          </div>
          <div class="flex gap-2">
            <HollowButton onClick={() => view(entry.id)} testid="diagram-history-view">
              {$LL.diagramHistoryView()}
            </HollowButton>
            <!-- the newest is what is drawn now -->
            {#if canRestore && index > 0}
              <SolidButton onClick={() => restore(entry.id)} disabled={restoring} testid="diagram-history-restore">
                {$LL.diagramRestore()}
              </SolidButton>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
  </div>
</Modal>
