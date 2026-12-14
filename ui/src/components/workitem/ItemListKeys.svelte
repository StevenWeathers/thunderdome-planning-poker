<script lang="ts">
  import { registerActions, runShortcut, type PageAction } from '../work/shortcuts';
  import LL from '../../i18n/i18n-svelte';

  // Moves about the work items of a list, the backlog or the board with the keyboard. The focus marks the item moved
  // to, so Enter opens it as its link does. Rows are marked data-nav-item and their links data-nav-link.
  interface Props {
    /** whether items have boxes to tick */
    selectable?: boolean;
    selectedCount?: number;
    onClear?: () => void;
    /** whether the items are in columns marked data-nav-column, which the arrows move between */
    columns?: boolean;
  }

  let { selectable = false, selectedCount = 0, onClear = () => {}, columns = false }: Props = $props();

  const focused = () => document.activeElement?.closest<HTMLElement>('[data-nav-item]') ?? null;

  const itemsIn = (root: ParentNode) =>
    Array.from(root.querySelectorAll<HTMLElement>('[data-nav-item]')).filter(
      item => !item.closest('[role="dialog"]') && !item.inert && item.querySelector('[data-nav-link]'),
    );

  function focus(item: HTMLElement | undefined) {
    const link = item?.querySelector<HTMLElement>('[data-nav-link]');
    link?.focus();
    link?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }

  function step(by: 1 | -1) {
    const items = itemsIn(document);
    const current = focused();
    const index = current ? items.indexOf(current) : -1;
    if (index < 0) {
      focus(by > 0 ? items[0] : items[items.length - 1]);
      return;
    }
    focus(items[Math.min(Math.max(index + by, 0), items.length - 1)]);
  }

  // to the same place in the nearest column that way with a card, within the card's swimlane
  function across(arrow: 1 | -1) {
    const current = focused();
    const column = current?.closest<HTMLElement>('[data-nav-column]');
    if (!current || !column) {
      return;
    }
    // right to left, the columns run the other way
    const by = getComputedStyle(column).direction === 'rtl' ? -arrow : arrow;
    const lane: ParentNode = column.closest('[data-nav-lane]') ?? document;
    const all = Array.from(lane.querySelectorAll<HTMLElement>('[data-nav-column]'));
    const row = itemsIn(column).indexOf(current);
    for (let at = all.indexOf(column) + by; at >= 0 && at < all.length; at += by) {
      const items = itemsIn(all[at]);
      if (items.length) {
        focus(items[Math.min(row, items.length - 1)]);
        return;
      }
    }
  }

  const tick = () => focused()?.querySelector<HTMLInputElement>('input[type="checkbox"]')?.click();

  const actions = $derived.by(() => {
    const list = { group: 'list' as const, hidden: true };
    // the arrows are left to scroll the page until an item has the focus
    const onItem = () => focused() !== null;
    const found: PageAction[] = [
      { ...list, id: 'list-next', key: 'j', label: $LL.shortcutNextItem(), run: () => step(1) },
      { ...list, id: 'list-next-arrow', key: 'ArrowDown', label: $LL.shortcutNextItem(), run: () => step(1), when: onItem },
      { ...list, id: 'list-previous', key: 'k', label: $LL.shortcutPreviousItem(), run: () => step(-1) },
      {
        ...list,
        id: 'list-previous-arrow',
        key: 'ArrowUp',
        label: $LL.shortcutPreviousItem(),
        run: () => step(-1),
        when: onItem,
      },
    ];
    if (columns) {
      found.push(
        {
          ...list,
          id: 'list-column-previous',
          key: 'ArrowLeft',
          label: $LL.shortcutPreviousColumn(),
          run: () => across(-1),
          when: onItem,
        },
        {
          ...list,
          id: 'list-column-next',
          key: 'ArrowRight',
          label: $LL.shortcutNextColumn(),
          run: () => across(1),
          when: onItem,
        },
      );
    }
    if (selectable) {
      found.push(
        { ...list, id: 'list-select', key: 'x', label: $LL.shortcutSelectItem(), run: tick, when: onItem },
        {
          ...list,
          id: 'list-clear',
          key: 'Escape',
          label: $LL.shortcutClearSelection(),
          run: onClear,
          when: () => selectedCount > 0,
        },
      );
    }

    return found;
  });

  $effect(() => registerActions(actions));
</script>

<svelte:window onkeydown={event => runShortcut(event, actions)} />
