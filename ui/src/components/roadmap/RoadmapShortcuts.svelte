<script lang="ts">
  import { onDestroy, tick } from 'svelte';
  import { registerActions, runShortcut, showShortcutHelp, type PageAction } from '../work/shortcuts';
  import { focusedStop, focusElement, focusStopActions } from '../work/focusStops';
  import { roadmapDisplays, type RoadmapDisplay } from './roadmapView';
  import LL from '../../i18n/i18n-svelte';

  import type { RoadmapItem } from '../../types/roadmap';

  // The keys of a roadmap. Its list of items, which every way of showing it has below, is marked data-roadmap-stop,
  // and what draws an item on the timeline, data-row-id.
  interface Props {
    /** the items the view shows */
    items: RoadmapItem[];
    canManage: boolean;
    viewNames: Record<RoadmapDisplay, string>;
    onView: (display: RoadmapDisplay) => void;
    onAdd: () => void;
    onCreate: () => void;
  }

  let { items, canManage, viewNames, onView, onAdd, onCreate }: Props = $props();

  const stops = () => Array.from(document.querySelectorAll<HTMLElement>('[data-roadmap-stop]'));
  const focused = () => focusedStop(stops());
  const itemOf = (stop: HTMLElement | null) => items.find(item => item.id === stop?.dataset.itemId);
  const datable = (item: RoadmapItem | undefined) => Boolean(item && item.canEdit && !item.restricted && !item.archived);

  // to the item's bar on the timeline, or its date field when it has none, where the arrows and typing change its dates
  async function editDates() {
    const id = itemOf(focused())?.id;
    onView('timeline');
    await tick();
    focusElement(document.querySelector<HTMLElement>(`[data-row-id="${id}"]`));
  }

  const actions = $derived.by(() => {
    // the palette runs these once it has closed and given the focus back
    const page = { within: () => document.querySelector('[data-roadmap-page]') };
    const keyOnly = { hidden: true };
    const found: PageAction[] = [];

    if (canManage) {
      found.push(
        { ...page, id: 'roadmap-add', key: 'n', label: $LL.roadmapAddItems(), run: onAdd },
        { ...page, id: 'roadmap-create-work-item', key: 'c', label: $LL.roadmapCreateItem(), run: onCreate },
      );
    }

    found.push(
      ...focusStopActions({
        stops,
        laneOf: stop => stop,
        id: 'roadmap',
        labels: { next: $LL.roadmapShortcutNext(), previous: $LL.roadmapShortcutPrevious(), left: '', right: '' },
        // left and right are the timeline's
      }).filter(action => action.key !== 'ArrowLeft' && action.key !== 'ArrowRight'),
      {
        ...keyOnly,
        id: 'roadmap-open',
        key: 'Enter',
        once: true,
        label: $LL.shortcutOpenItem(),
        run: () => focused()?.querySelector<HTMLElement>('a')?.click(),
        // on a button within the item, Enter presses that button
        when: () => stops().includes(document.activeElement as HTMLElement),
      },
    );

    if (items.some(datable)) {
      // the timeline and Escape below handle the last three, which are here to be listed
      const listed = { ...keyOnly, run: () => {}, when: () => false };
      found.push(
        {
          ...keyOnly,
          id: 'roadmap-dates',
          key: 'e',
          once: true,
          label: $LL.roadmapShortcutDates(),
          run: editDates,
          when: () => datable(itemOf(focused())),
        },
        { ...listed, id: 'roadmap-move-back', key: 'ArrowLeft', label: $LL.roadmapShortcutMove() },
        { ...listed, id: 'roadmap-move-on', key: 'ArrowRight', label: $LL.roadmapShortcutMove() },
        { ...listed, id: 'roadmap-end-back', key: 'Shift+ArrowLeft', label: $LL.roadmapShortcutEnd() },
        { ...listed, id: 'roadmap-end-on', key: 'Shift+ArrowRight', label: $LL.roadmapShortcutEnd() },
        { ...listed, id: 'roadmap-back', key: 'Escape', label: $LL.roadmapShortcutBack() },
      );
    }

    roadmapDisplays.forEach((display, at) =>
      found.push({
        ...page,
        id: `roadmap-view-${display}`,
        key: String(at + 1),
        label: $LL.roadmapShortcutView({ view: viewNames[display] }),
        run: () => onView(display),
      }),
    );

    found.push({ id: 'roadmap-help', key: '?', label: $LL.shortcutHelp(), run: () => ($showShortcutHelp = true) });

    return found;
  });

  $effect(() => registerActions(actions));
  onDestroy(() => ($showShortcutHelp = false));

  function handleKeydown(event: KeyboardEvent) {
    // from the timeline back to the item in the list
    const id = (event.target as HTMLElement).closest?.<HTMLElement>('[data-row-id]')?.dataset.rowId;
    if (event.key === 'Escape' && id && !event.defaultPrevented) {
      focusElement(stops().find(stop => stop.dataset.itemId === id));
      return;
    }
    runShortcut(event, actions);
  }
</script>

<svelte:window onkeydown={handleKeydown} />
