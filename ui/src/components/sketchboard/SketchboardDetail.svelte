<script lang="ts">
  // one sketchboard, saved as it is drawn on
  import { onMount } from 'svelte';
  import SketchboardEditor from './SketchboardEditor.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { createSaver, type SaveState } from './sketchSync';
  import { apiErrorCode } from '../workitem/itemLookups';
  import { guardLeaving } from '../../leaveGuard';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sketchboard } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the owner of the sketchboard */
    apiPrefix: string;
    sketchboardId: string;
    readOnly?: boolean;
    onLoaded?: (sketchboard: Sketchboard) => void;
  }

  let { xfetch, notifications, apiPrefix, sketchboardId, readOnly = false, onLoaded }: Props = $props();

  const path = $derived(`${apiPrefix}/sketchboards/${sketchboardId}`);

  let sketchboard = $state.raw<Sketchboard>();
  let loads = $state(0);
  let saveState = $state<SaveState>('saved');
  let changedElsewhere = $state(false);
  let leaving = $state.raw<() => void>();
  let saver: ReturnType<typeof createSaver> | undefined;
  let revision = 0;

  function load() {
    xfetch(path)
      .then(res => res.json())
      .then(result => {
        const found: Sketchboard = result.data;
        revision = found.revision;
        changedElsewhere = false;
        saveState = 'saved';
        saver = createSaver({
          elements: found.elements ?? [],
          send: async change => {
            const saved = await xfetch(`${path}/elements`, { method: 'PATCH', body: change }).then(res => res.json());
            // a revision skipped is a save by someone else
            if (saved.data.revision !== revision + 1) changedElsewhere = true;
            revision = saved.data.revision;
          },
          onState: (state, error) => {
            saveState = state;
            if (state === 'failed') void failed(error);
          },
        });
        sketchboard = found;
        loads++;
        onLoaded?.(found);
      })
      .catch(() => {
        notifications.danger($LL.sketchboardLoadError());
      });
  }

  async function failed(error: unknown) {
    const code = await apiErrorCode(error);
    notifications.danger(code === 'SKETCHBOARD_FULL' ? $LL.sketchboardFull() : $LL.sketchboardSaveError());
  }

  onMount(() => {
    load();
    const unguard = guardLeaving({
      holds: () => !!saver?.pending(),
      // saving is usually all it takes, the person is only asked when it can't be done
      ask: proceed => void saver?.flush().then(() => (saver?.pending() ? (leaving = proceed) : proceed())),
    });
    return () => {
      unguard();
      void saver?.flush();
    };
  });
</script>

{#if sketchboard}
  {#if sketchboard.description}
    <p class="mb-2 whitespace-pre-line break-words text-gray-600 dark:text-gray-400">{sketchboard.description}</p>
  {/if}
  <div class="mb-2 flex min-h-8 flex-wrap items-center justify-end gap-2 text-sm text-gray-600 dark:text-gray-400">
    {#if changedElsewhere}
      <span role="alert">{$LL.sketchboardChangedElsewhere()}</span>
      <SolidButton onClick={load} testid="sketchboard-reload">{$LL.sketchboardReload()}</SolidButton>
    {/if}
    <span role="status" data-testid="sketchboard-state">
      {#if readOnly}
        {$LL.sketchboardReadOnly()}
      {:else if saveState === 'saving'}
        {$LL.sketchboardSaving()}
      {:else if saveState === 'failed'}
        {$LL.sketchboardNotSaved()}
      {:else}
        {$LL.sketchboardAllSaved()}
      {/if}
    </span>
  </div>
  {#key loads}
    <SketchboardEditor
      initial={sketchboard.elements}
      {readOnly}
      fileName={sketchboard.name}
      onchange={elements => saver?.changed(elements)}
      onfull={() => notifications.danger($LL.sketchboardFull())}
    />
  {/key}
{/if}
{#if leaving}
  <DeleteConfirmation
    toggleDelete={() => (leaving = undefined)}
    handleDelete={() => {
      const proceed = leaving;
      leaving = undefined;
      saver = undefined;
      proceed?.();
    }}
    permanent={false}
    ariaLabel={$LL.sketchboardNotSaved()}
    confirmText={$LL.sketchboardLeaveConfirm()}
    confirmBtnText={$LL.sketchboardLeave()}
  />
{/if}
