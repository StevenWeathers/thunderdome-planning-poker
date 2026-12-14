<script lang="ts">
  import { GripVertical } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** the editor, whose children are the page's blocks. The handle is placed within its parent */
    root: HTMLElement | undefined;
    /** puts the block at one place before the block now at another, or at the end */
    onMove: (from: number, to: number) => void;
  }

  let { root, onMove }: Props = $props();

  // how close to the edge of the window a block being dragged scrolls the page
  const EDGE = 60;

  // the block the handle is beside, and where it goes if let go now
  let held = $state<number | null>(null);
  let top = $state(0);
  let dragging = $state(false);
  let target = $state(0);
  let lineAt = $state(0);

  const blocks = () => [...(root?.children ?? [])] as HTMLElement[];
  const within = (y: number) => y - root!.parentElement!.getBoundingClientRect().top;

  function hold(event: PointerEvent) {
    if (dragging) {
      return;
    }
    const all = blocks();
    const index = all.findIndex(block => {
      const box = block.getBoundingClientRect();

      return event.clientY >= box.top && event.clientY <= box.bottom;
    });
    // between blocks it stays by the last one, so it can be reached
    if (index >= 0) {
      held = index;
      top = within(all[index].getBoundingClientRect().top);
    }
  }

  $effect(() => {
    const area = root?.parentElement;
    if (!area) {
      return;
    }
    const drop = () => {
      if (!dragging) {
        held = null;
      }
    };
    area.addEventListener('pointermove', hold);
    area.addEventListener('pointerdown', hold);
    area.addEventListener('pointerleave', drop);
    // what is typed moves the blocks
    area.addEventListener('keydown', drop);

    return () => {
      area.removeEventListener('pointermove', hold);
      area.removeEventListener('pointerdown', hold);
      area.removeEventListener('pointerleave', drop);
      area.removeEventListener('keydown', drop);
    };
  });

  function aim(y: number) {
    const boxes = blocks().map(block => block.getBoundingClientRect());
    target = boxes.filter(box => box.top + box.height / 2 < y).length;
    lineAt = within(target < boxes.length ? boxes[target].top : boxes[boxes.length - 1].bottom);
  }

  function start(event: PointerEvent) {
    if (event.button !== 0) {
      return;
    }
    // neither the cursor nor the selection moves
    event.preventDefault();
    event.stopPropagation();
    (event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);
    dragging = true;
    aim(event.clientY);
  }

  function move(event: PointerEvent) {
    if (!dragging) {
      return;
    }
    if (event.clientY < EDGE) {
      window.scrollBy(0, -20);
    } else if (event.clientY > window.innerHeight - EDGE) {
      window.scrollBy(0, 20);
    }
    aim(event.clientY);
  }

  function finish() {
    if (dragging && held !== null) {
      onMove(held, target);
    }
    dragging = false;
    held = null;
  }

  function cancel() {
    dragging = false;
    held = null;
  }
</script>

<svelte:window onkeydown={event => dragging && event.key === 'Escape' && cancel()} />

{#if held !== null}
  <!-- the keyboard moves blocks with Alt, Shift and the arrows -->
  <button
    type="button"
    tabindex="-1"
    class="cursor-grab rounded text-gray-400 hover:bg-gray-100 hover:text-gray-700 dark:hover:bg-gray-700 dark:hover:text-gray-200"
    style="position: absolute; top: {top}px; inset-inline-start: 0.25rem; padding: 2px; border: 0; touch-action: none"
    aria-label={$LL.richTextMoveBlock()}
    title={$LL.richTextMoveBlockHint()}
    onpointerdown={start}
    onpointermove={move}
    onpointerup={finish}
    onpointercancel={cancel}
  >
    <GripVertical size={16} aria-hidden="true" />
  </button>
{/if}

{#if dragging}
  <div
    class="bg-indigo-500"
    style="position: absolute; top: {lineAt - 1}px; left: 0; right: 0; height: 2px"
    aria-hidden="true"
  ></div>
{/if}
