<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import {
    STATUS_COLORS,
    dateToken,
    type BlockDialog,
    includeToken,
    parseInline,
    parseReport,
    reportToken,
    statusClasses,
    statusToken,
    type StatusColor,
  } from './wikiBlocks';
  import { diagramToken, parseDiagramToken } from './diagramBlock';
  import { parseSketchboardToken, sketchboardToken } from './sketchboardBlock';
  import type { WikiSketchboard } from '../../types/sketchboard';
  import LL from '../../i18n/i18n-svelte';
  import type { WikiDiagram } from '../../types/diagram';

  // Makes, or changes, a block from choices rather than from the text it is kept as: a date or a status that stands
  // among the words of a page, or a report of pages or an included page that stands in a paragraph of its own.
  interface Props {
    kind: BlockDialog;
    /** the text of the one being changed, none for a new one */
    existing: string | null;
    /** the names of the wiki's labels, which a report can be for */
    labels?: string[];
    /** the pages that can be included */
    pages?: { id: string; title: string }[];
    /** reads the diagrams a page can show */
    findDiagrams?: () => Promise<WikiDiagram[]>;
    findSketchboards?: () => Promise<WikiSketchboard[]>;
    onApply: (text: string) => void;
    onClose: () => void;
  }

  let { kind, existing, labels = [], pages = [], findDiagrams, findSketchboards, onApply, onClose }: Props = $props();

  const today = () => dateToken(new Date()).slice('{{date:'.length, -2);
  const start = untrack(() => parseInline(existing ?? ''));
  const report = untrack(() =>
    kind === 'report' && existing?.startsWith('{{report:') ? parseReport(existing.slice('{{report:'.length, -2)) : {},
  );
  let date = $state(start?.kind === 'date' ? start.date : today());
  let color = $state<StatusColor>(start?.kind === 'status' ? start.color : 'gray');
  let label = $state(start?.kind === 'status' ? start.label : '');
  let reportLabel = $state(report.label ?? '');
  let review = $state(report.review ?? '');
  let owner = $state(report.owner ?? '');
  let page = $state(
    untrack(() => (kind === 'include' && existing?.startsWith('{{include:') ? existing.slice('{{include:'.length, -2).trim() : '')),
  );

  const sketched = untrack(() => (kind === 'sketchboard' ? parseSketchboardToken(existing ?? '') : null));
  let boards = $state.raw<WikiSketchboard[] | null>(null);
  let boardId = $state(sketched?.sketchboardId ?? '');
  // 0 stands for the newest published one
  let boardVersion = $state(sketched?.version ?? 0);
  untrack(() => {
    if (kind === 'sketchboard') {
      findSketchboards?.()
        .then(list => (boards = list))
        .catch(() => (failed = true));
    }
  });
  const board = $derived(boards?.find(found => found.id === boardId && found.version > 0));
  const shownBoardVersion = $derived(boardVersion || (board?.version ?? 0));

  const drawn = untrack(() => (kind === 'diagram' ? parseDiagramToken(existing ?? '') : null));
  let diagrams = $state.raw<WikiDiagram[] | null>(null);
  let failed = $state(false);
  let diagramId = $state(drawn?.diagramId ?? '');
  // 0 stands for the newest published one
  let diagramVersion = $state(drawn?.version ?? 0);
  untrack(() => {
    if (kind === 'diagram') {
      findDiagrams?.()
        .then(list => (diagrams = list))
        .catch(() => (failed = true));
    }
  });
  const diagram = $derived(diagrams?.find(found => found.id === diagramId && found.version > 0));
  const shownVersion = $derived(diagramVersion || (diagram?.version ?? 0));

  const colorNames = $derived<Record<StatusColor, string>>({
    gray: $LL.wikiBlockColorGray(),
    blue: $LL.colorBlue(),
    green: $LL.colorGreen(),
    yellow: $LL.colorYellow(),
    red: $LL.colorRed(),
    purple: $LL.colorPurple(),
  });

  const title = $derived(
    {
      date: $LL.wikiBlockDate(),
      status: $LL.workItemStatus(),
      report: $LL.wikiBlockReport(),
      include: $LL.wikiBlockInclude(),
      diagram: $LL.wikiBlockDiagram(),
      sketchboard: $LL.sketchboards(),
    }[kind],
  );

  // a brace would end the text it is kept as
  const cleanLabel = $derived(label.replace(/[{}]/g, '').trim());
  const canApply = $derived(
    kind === 'date' ? /^\d{4}-\d{2}-\d{2}$/.test(date) : kind === 'status' ? !!cleanLabel : kind === 'include' ? !!page : kind === 'diagram' ? !!diagram : kind === 'sketchboard' ? !!board : true,
  );
  const field =
    'w-full rounded border-2 border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100';

  function apply(event: SubmitEvent) {
    event.preventDefault();
    if (!canApply) {
      return;
    }
    onApply(
      kind === 'date'
        ? `{{date:${date}}}`
        : kind === 'status'
          ? statusToken(color, cleanLabel)
          : kind === 'include'
            ? includeToken(page)
            : kind === 'diagram'
              ? diagramToken({ diagramId, version: shownVersion })
            : kind === 'sketchboard'
              ? sketchboardToken({ sketchboardId: boardId, version: shownBoardVersion })
            : reportToken({ label: reportLabel, review, owner }),
    );
  }
</script>

<Modal closeModal={onClose} ariaLabel={title} widthClasses="md:w-1/3">
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={apply} data-testid="wiki-block-dialog">
    <h2 class="text-xl font-semibold">{title}</h2>

    {#if kind === 'date'}
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockDate()}</span>
        <input type="date" class={field} bind:value={date} required data-testid="wiki-block-date" />
      </label>
    {:else if kind === 'status'}
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockStatusLabel()}</span>
        <input class={field} bind:value={label} maxlength="50" required data-testid="wiki-block-label" />
      </label>
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockStatusColor()}</span>
        <select class={field} bind:value={color} data-testid="wiki-block-color">
          {#each STATUS_COLORS as option (option)}
            <option value={option}>{colorNames[option]}</option>
          {/each}
        </select>
      </label>
      {#if cleanLabel}
        <p aria-label={$LL.wikiItemsPreview()}>
          <span class="rounded px-2 py-0.5 text-sm font-medium {statusClasses[color]}">{cleanLabel}</span>
        </p>
      {/if}
    {:else if kind === 'include'}
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockChoosePage()}</span>
        <select class={field} bind:value={page} required data-testid="wiki-block-page">
          <option value="">{$LL.wikiBlockChoosePage()}</option>
          {#each pages as found (found.id)}
            <option value={found.id}>{found.title}</option>
          {/each}
        </select>
      </label>
    {:else if kind === 'diagram'}
      {#if failed}
        <p role="alert" class="text-red-600 dark:text-red-400">{$LL.wikiBlockUnavailable()}</p>
      {:else if diagrams && !diagrams.length}
        <p>{$LL.diagramsNone()}</p>
      {:else}
        <label class="block">
          <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockChooseDiagram()}</span>
          <select
            class={field}
            bind:value={diagramId}
            onchange={() => (diagramVersion = 0)}
            required
            data-testid="wiki-block-diagram"
          >
            <option value="">{$LL.wikiBlockChooseDiagram()}</option>
            {#each diagrams ?? [] as found (found.id)}
              <option value={found.id} disabled={!found.version}>
                {found.projectName || found.ownerName}: {found.name}{found.version ? '' : ` (${$LL.diagramUnpublished()})`}
              </option>
            {/each}
          </select>
        </label>
        {#if diagram}
          <label class="block">
            <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.diagramVersions()}</span>
            <select
              class={field}
              value={shownVersion}
              onchange={event => (diagramVersion = Number(event.currentTarget.value))}
              data-testid="wiki-block-diagram-version"
            >
              {#each { length: diagram.version }, index (index)}
                <option value={diagram.version - index}>
                  {$LL.diagramVersionNumber({ version: diagram.version - index })}
                </option>
              {/each}
            </select>
          </label>
        {/if}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiBlockDiagramHint()}</p>
      {/if}
    {:else if kind === 'sketchboard'}
      {#if failed}
        <p role="alert" class="text-red-600 dark:text-red-400">{$LL.wikiBlockUnavailable()}</p>
      {:else if boards && !boards.length}
        <p>{$LL.workItemSketchboardNone()}</p>
      {:else}
        <label class="block">
          <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.workItemSketchboardChoose()}</span>
          <select
            class={field}
            bind:value={boardId}
            onchange={() => (boardVersion = 0)}
            required
            data-testid="wiki-block-sketchboard"
          >
            <option value="">{$LL.workItemSketchboardChoose()}</option>
            {#each boards ?? [] as found (found.id)}
              <option value={found.id} disabled={!found.version}>
                {found.ownerName}: {found.name}{found.version ? '' : ` (${$LL.diagramUnpublished()})`}
              </option>
            {/each}
          </select>
        </label>
        {#if board}
          <label class="block">
            <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.diagramVersions()}</span>
            <select
              class={field}
              value={shownBoardVersion}
              onchange={event => (boardVersion = Number(event.currentTarget.value))}
              data-testid="wiki-block-sketchboard-version"
            >
              {#each { length: board.version }, index (index)}
                <option value={board.version - index}>
                  {$LL.diagramVersionNumber({ version: board.version - index })}
                </option>
              {/each}
            </select>
          </label>
        {/if}
        <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiBlockSketchboardHint()}</p>
      {/if}
    {:else}
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiLabels()}</span>
        <select class={field} bind:value={reportLabel} data-testid="wiki-block-report-label">
          <option value="">{$LL.wikiBlockAnyLabel()}</option>
          {#each labels as name (name)}
            <option value={name}>{name}</option>
          {/each}
          {#if reportLabel && !labels.some(name => name.toLowerCase() === reportLabel.toLowerCase())}
            <option value={reportLabel}>{reportLabel}</option>
          {/if}
        </select>
      </label>
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiReviewBy()}</span>
        <select class={field} bind:value={review} data-testid="wiki-block-report-review">
          <option value="">{$LL.wikiBlockReviewAny()}</option>
          <option value="overdue">{$LL.wikiBlockReviewOverdue()}</option>
          <option value="due">{$LL.wikiBlockReviewDue()}</option>
          <option value="none">{$LL.wikiBlockReviewNone()}</option>
        </select>
      </label>
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiOwner()}</span>
        <select class={field} bind:value={owner} data-testid="wiki-block-report-owner">
          <option value="">{$LL.wikiBlockOwnerAny()}</option>
          <option value="me">{$LL.wikiBlockOwnerMe()}</option>
        </select>
      </label>
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!canApply} testid="wiki-block-apply">
        {existing ? $LL.update() : kind === 'diagram' ? $LL.wikiBlockDiagramInsert() : $LL.wikiItemsInsert()}
      </SolidButton>
    </div>
  </form>
</Modal>
