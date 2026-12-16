<script lang="ts">
  import { tick } from 'svelte';
  import { dropPlace, keyPlace, zoneAt, type DropPlace, type DropZone, type KeyMove } from './treeDrop';
  import { sortedChildren } from './treeOrder';
  import { Lock } from '@lucide/svelte';
  import WikiApprovalBadge from './WikiApprovalBadge.svelte';
  import WikiVerifyBadge from './WikiVerifyBadge.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { WikiPageSummary } from '../../types/wiki';

  interface Props {
    /** every page, in order among their siblings */
    pages: WikiPageSummary[];
    /** the address of the wiki, a page's is under it */
    basePath: string;
    selected?: string;
    /** whether pages can be moved, by dragging or with Alt+Shift and the arrow keys */
    canMove?: boolean;
    /** moves a page, and says whether it was */
    onMove?: (pageId: string, place: DropPlace) => Promise<boolean>;
  }

  let { pages, basePath, selected, canMove = false, onMove }: Props = $props();

  const MIME = 'application/x-thunderdome-wiki-page';

  const children = (parentId: string | null) => sortedChildren(pages, parentId);

  let dragId = $state<string | null>(null);
  let over = $state<{ id: string; zone: DropZone } | null>(null);
  let announcement = $state('');
  let root: HTMLElement | undefined;

  function reset() {
    dragId = null;
    over = null;
  }

  async function move(pageId: string, place: DropPlace): Promise<boolean> {
    const moved = (await onMove?.(pageId, place)) ?? false;
    if (!moved) {
      return false;
    }
    const title = pages.find(page => page.id === pageId)?.title ?? '';
    const position = place.position + 1;
    const total = pages.filter(page => page.parentId === place.parentId && page.id !== pageId).length + 1;
    const parent = pages.find(page => page.id === place.parentId);
    announcement = parent
      ? $LL.wikiMovedTo({ title, position, total, parent: parent.title })
      : $LL.wikiMovedToTop({ title, position, total });

    return true;
  }

  function dragStart(event: DragEvent, page: WikiPageSummary) {
    if (!canMove || !event.dataTransfer) {
      return;
    }
    dragId = page.id;
    // a dragged link carries its address, which dropping it where no row takes it would otherwise go to
    event.dataTransfer.clearData();
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData(MIME, page.id);
  }

  function dragOver(event: DragEvent, page: WikiPageSummary) {
    if (!canMove || !dragId) {
      return;
    }
    const row = event.currentTarget as HTMLElement;
    const rect = row.getBoundingClientRect();
    const zone = zoneAt(event.clientY - rect.top, rect.height);
    if (dropPlace(pages, dragId, page.id, zone)) {
      // allowing the drop is what makes the row one to drop on
      event.preventDefault();
      if (event.dataTransfer) {
        event.dataTransfer.dropEffect = 'move';
      }
      if (over?.id !== page.id || over.zone !== zone) {
        over = { id: page.id, zone };
      }
    } else {
      over = null;
    }
  }

  function drop(event: DragEvent, page: WikiPageSummary) {
    if (!canMove || !dragId) {
      return;
    }
    event.preventDefault();
    const row = event.currentTarget as HTMLElement;
    const rect = row.getBoundingClientRect();
    const place = dropPlace(pages, dragId, page.id, zoneAt(event.clientY - rect.top, rect.height));
    const id = dragId;
    reset();
    if (place) {
      move(id, place);
    }
  }

  const KEYS: Record<string, KeyMove> = { ArrowUp: 'up', ArrowDown: 'down' };

  async function keyDown(event: KeyboardEvent, page: WikiPageSummary) {
    if (!canMove || !event.altKey || !event.shiftKey || event.ctrlKey || event.metaKey) {
      return;
    }
    // in and out follow the direction text is read in
    const rtl = getComputedStyle(event.currentTarget as HTMLElement).direction === 'rtl';
    const step: KeyMove | undefined =
      KEYS[event.key] ??
      (event.key === 'ArrowRight' ? (rtl ? 'out' : 'in') : event.key === 'ArrowLeft' ? (rtl ? 'in' : 'out') : undefined);
    if (!step) {
      return;
    }
    event.preventDefault();
    const place = keyPlace(pages, page.id, step);
    if (place && (await move(page.id, place))) {
      // the row is made again where it is now, which takes the focus with it
      await tick();
      root?.querySelector<HTMLElement>(`a[data-page-id="${page.id}"]`)?.focus();
    }
  }

  const rowClass = (page: WikiPageSummary) => {
    const marked = over?.id === page.id ? over.zone : null;

    return [
      'block break-words rounded px-2 py-1',
      page.id === selected ? 'bg-indigo-100 font-semibold dark:bg-indigo-900' : 'hover:bg-gray-200 dark:hover:bg-gray-700',
      dragId === page.id ? 'opacity-50' : '',
      marked === 'before' ? 'border-t-2 border-indigo-500' : '',
      marked === 'after' ? 'border-b-2 border-indigo-500' : '',
      marked === 'inside' ? 'bg-indigo-200 ring-2 ring-indigo-500 dark:bg-indigo-800' : '',
    ].join(' ');
  };
</script>

{#snippet level(parentId: string | null)}
  <ul class={parentId ? 'ms-4' : ''}>
    {#each children(parentId) as page (page.id)}
      <li>
        <a
          class={rowClass(page)}
          href="{basePath}/{page.id}"
          data-page-id={page.id}
          data-testid="wiki-tree-page"
          aria-current={page.id === selected ? 'page' : undefined}
          aria-keyshortcuts={canMove ? 'Alt+Shift+ArrowUp Alt+Shift+ArrowDown Alt+Shift+ArrowLeft Alt+Shift+ArrowRight' : undefined}
          draggable={canMove ? 'true' : undefined}
          ondragstart={event => dragStart(event, page)}
          ondragover={event => dragOver(event, page)}
          ondragleave={() => {
            if (over?.id === page.id) {
              over = null;
            }
          }}
          ondrop={event => drop(event, page)}
          ondragend={reset}
          onkeydown={event => keyDown(event, page)}
        >
          {#if page.icon}<span class="me-1" aria-hidden="true">{page.icon}</span>{/if}{page.title}
          {#if page.restricted}
            <Lock class="ms-1 inline h-3 w-3 text-gray-500 dark:text-gray-400" aria-label={$LL.wikiRestricted()} />
          {/if}
          <WikiVerifyBadge status={page.verification} compact />
          {#if page.approvalStatus}
            <WikiApprovalBadge status={page.approvalStatus} changed={page.approvalChanged} compact />
          {/if}
        </a>
        {#if children(page.id).length}
          {@render level(page.id)}
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

<div bind:this={root}>
  {@render level(null)}
  <p class="sr-only" role="status" aria-live="polite" data-testid="wiki-tree-announcement">{announcement}</p>
</div>
