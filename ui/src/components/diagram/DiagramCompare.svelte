<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import { compareImage, kindColors, type ChangeKind } from './diagramCompare';
  import { shapeName } from './diagramNames';
  import { withImages } from './diagramImages';
  import { diagramFilesPrefix } from './diagramScope';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramData, DiagramEdge, DiagramNode, DiagramVersion } from '../../types/diagram';
  import type { DiagramTheme } from './diagramRender';

  interface Drawing {
    name: string;
    data: DiagramData;
  }

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    diagramPath: string;
    /** the drawing as it is now */
    current: Drawing;
    versions: DiagramVersion[];
    /** the version first compared with the current drawing */
    version: number;
    onClose: () => void;
  }

  let { xfetch, notifications, diagramPath, current, versions, version, onClose }: Props = $props();

  // 0 stands for the current drawing
  // svelte-ignore state_referenced_locally
  let from = $state(version);
  let to = $state(0);
  let theme = $state<DiagramTheme>('light');
  let read = $state.raw<Record<number, Drawing>>({});

  const asked = new Set<number>();
  $effect(() => {
    for (const number of [from, to]) {
      if (!number || asked.has(number)) continue;
      asked.add(number);
      xfetch(`${diagramPath}/versions/${number}`)
        .then(res => res.json())
        .then(result => (read = { ...read, [number]: result.data }))
        .catch(() => {
          asked.delete(number);
          notifications.danger($LL.diagramLoadError());
        });
    }
  });

  const before = $derived(from ? read[from] : current);
  const after = $derived(to ? read[to] : current);
  // both with the pictures their shapes show
  let drawings = $state.raw<[DiagramData, DiagramData] | null>(null);

  $effect(() => {
    if (!before || !after) {
      drawings = null;
      return;
    }
    const wanted = [before.data, after.data];
    const prefix = diagramFilesPrefix(diagramPath.split('/diagrams/')[0]);
    let stale = false;
    void Promise.all(wanted.map(data => withImages(prefix, data))).then(([was, is]) => {
      if (!stale) drawings = [was, is];
    });

    return () => (stale = true);
  });

  const compared = $derived(drawings ? compareImage(drawings[0], drawings[1], theme) : null);

  const kindName = (kind: ChangeKind) =>
    ({
      added: $LL.diagramAdded(),
      removed: $LL.diagramRemoved(),
      changed: $LL.diagramChanged(),
      moved: $LL.diagramMovedChange(),
    })[kind];

  const firstLine = (text: string) => text.split('\n')[0].trim();

  /** what a shape or connector is called in the list */
  function describe(item: DiagramNode | DiagramEdge) {
    if (!('from' in item)) return [shapeName($LL, item.type), firstLine(item.text)].filter(Boolean).join(': ');
    // a removed connector's shapes may be of the earlier drawing only
    const nodes = [...(after?.data.nodes ?? []), ...(before?.data.nodes ?? [])];
    const end = (id: string) => {
      const node = nodes.find(n => n.id === id);

      return node ? firstLine(node.text) || shapeName($LL, node.type) : '?';
    };
    const ends = `${end(item.from)} → ${end(item.to)}`;

    return `${$LL.diagramConnector()}: ${ends}${item.text ? ` (${firstLine(item.text)})` : ''}`;
  }

  onMount(() => {
    theme = document.documentElement.classList.contains('dark') ? 'dark' : 'light';
  });

  const selectClass =
    'rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramCompare()} widthClasses="md:w-5/6 lg:w-5/6">
  <div class="space-y-3 pt-8 text-gray-800 dark:text-gray-200" data-testid="diagram-compare">
    <div class="flex flex-wrap items-end gap-3">
      {#snippet picker(label: string, value: number, pick: (value: number) => void, testid: string)}
        <label class="block">
          <span class="mb-1 block font-semibold">{label}</span>
          <select
            class={selectClass}
            {value}
            onchange={event => pick(Number(event.currentTarget.value))}
            data-testid={testid}
          >
            <option value={0}>{$LL.diagramCurrentDrawing()}</option>
            {#each versions as entry (entry.version)}
              <option value={entry.version}>{$LL.diagramVersionNumber({ version: entry.version })}</option>
            {/each}
          </select>
        </label>
      {/snippet}
      {@render picker($LL.diagramCompareFrom(), from, value => (from = value), 'diagram-compare-from')}
      {@render picker($LL.diagramCompareTo(), to, value => (to = value), 'diagram-compare-to')}
    </div>

    {#if compared}
      {#if before!.name !== after!.name}
        <p>{$LL.diagramCompareRenamed({ from: before!.name, to: after!.name })}</p>
      {/if}
      <div class="rounded border border-gray-300 dark:border-gray-700">
        <img
          class="mx-auto max-h-[50vh] max-w-full"
          src={compared.src}
          width={compared.width}
          height={compared.height}
          style="height: auto"
          alt={$LL.diagramCompare()}
        />
      </div>
      {#if !compared.changes.length}
        <p data-testid="diagram-compare-same">{$LL.diagramNoChanges()}</p>
      {:else}
        <ul class="max-h-48 space-y-1 overflow-y-auto">
          {#each compared.changes as change (change.item.id)}
            <li class="flex items-center gap-2" data-testid="diagram-change" data-kind={change.kind}>
              <span class="h-3 w-3 shrink-0 rounded-full" style:background-color={kindColors[change.kind]}></span>
              <span class="font-semibold">
                {kindName(change.kind)}{change.moved ? ` + ${$LL.diagramMovedChange()}` : ''}
              </span>
              <span class="min-w-0 truncate" dir="auto">{describe(change.item)}</span>
            </li>
          {/each}
        </ul>
      {/if}
    {/if}
  </div>
</Modal>
