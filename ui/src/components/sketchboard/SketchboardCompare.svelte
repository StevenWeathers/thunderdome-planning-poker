<script lang="ts">
  // two states of a board side by side, with what differs outlined and listed
  import SketchboardThumbnail from './SketchboardThumbnail.svelte';
  import { changeColors, compareElements, type SketchChange } from './sketchCompare';
  import { elementKindName } from './sketchNames';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SketchboardContent, SketchboardVersion } from '../../types/sketchboard';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the board */
    path: string;
    /** the board as it is now */
    current: SketchboardContent;
    versions: SketchboardVersion[];
    /** the version first compared with the current board */
    version: number;
    onBack: () => void;
  }

  let { xfetch, notifications, path, current, versions, version, onBack }: Props = $props();

  // 0 stands for the current board
  // svelte-ignore state_referenced_locally
  let from = $state(version);
  let to = $state(0);
  let read = $state.raw<Record<number, SketchboardContent>>({});

  const asked = new Set<number>();
  $effect(() => {
    for (const number of [from, to]) {
      if (!number || asked.has(number)) continue;
      asked.add(number);
      xfetch(`${path}/versions/${number}`)
        .then(res => res.json())
        .then(result => (read = { ...read, [number]: result.data.content }))
        .catch(() => {
          asked.delete(number);
          notifications.danger($LL.sketchboardLoadError());
        });
    }
  });

  const before = $derived(from ? read[from] : current);
  const after = $derived(to ? read[to] : current);
  const changes = $derived(before && after ? compareElements(before.elements, after.elements) : null);
  const frame = $derived(before && after ? [...before.elements, ...after.elements] : []);
  const outlines = (kinds: SketchChange['kind'][]) =>
    (changes ?? [])
      .filter(change => kinds.includes(change.kind))
      .map(change => ({ id: change.element.id, color: changeColors[change.kind] }));

  const kindName = (kind: SketchChange['kind']) =>
    ({
      added: $LL.diagramAdded(),
      removed: $LL.diagramRemoved(),
      changed: $LL.diagramChanged(),
      moved: $LL.diagramMovedChange(),
    })[kind];

  const describe = ({ element }: SketchChange) =>
    [elementKindName($LL, element.type), (element.text ?? '').split('\n')[0].trim()].filter(Boolean).join(': ');

  const selectClass =
    'rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<div class="space-y-3" data-testid="sketchboard-compare">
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
            <option value={entry.version}>{$LL.sketchVersionNumber({ version: entry.version })}</option>
          {/each}
        </select>
      </label>
    {/snippet}
    {@render picker($LL.diagramCompareFrom(), from, value => (from = value), 'sketchboard-compare-from')}
    {@render picker($LL.diagramCompareTo(), to, value => (to = value), 'sketchboard-compare-to')}
    <button type="button" class="ms-auto text-blue-600 hover:underline dark:text-sky-400" onclick={onBack}>
      {$LL.sketchVersions()}
    </button>
  </div>

  {#if changes && before && after}
    <div class="grid gap-2 md:grid-cols-2">
      {#each [{ content: before, number: from, kinds: ['removed', 'changed', 'moved'] as const }, { content: after, number: to, kinds: ['added', 'changed', 'moved'] as const }] as side, index (index)}
        <figure class="rounded border border-gray-300 dark:border-gray-700" data-testid="sketchboard-compare-side">
          <figcaption class="p-1 text-center text-sm font-semibold">
            {side.number ? $LL.sketchVersionNumber({ version: side.number }) : $LL.diagramCurrentDrawing()}
          </figcaption>
          <SketchboardThumbnail
            {xfetch}
            {path}
            background={side.content.background}
            elements={side.content.elements}
            outlines={outlines([...side.kinds])}
            {frame}
            label={side.number ? $LL.sketchVersionNumber({ version: side.number }) : $LL.diagramCurrentDrawing()}
            class="h-72"
          />
        </figure>
      {/each}
    </div>
    {#if !changes.length}
      <p data-testid="sketchboard-compare-same">{$LL.diagramNoChanges()}</p>
    {:else}
      <ul class="max-h-48 space-y-1 overflow-y-auto">
        {#each changes as change (change.element.id)}
          <li class="flex items-center gap-2" data-testid="sketchboard-change" data-kind={change.kind}>
            <span class="h-3 w-3 shrink-0 rounded-full" style:background-color={changeColors[change.kind]}></span>
            <span class="font-semibold">{kindName(change.kind)}</span>
            <span class="min-w-0 truncate" dir="auto">{describe(change)}</span>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</div>
