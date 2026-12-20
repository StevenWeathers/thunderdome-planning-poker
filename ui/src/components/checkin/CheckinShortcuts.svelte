<script lang="ts">
  import { onDestroy, tick } from 'svelte';
  import { registerActions, runShortcut, showShortcutHelp, type PageAction } from '../work/shortcuts';
  import { focusedStop, focusElement, focusStopActions } from '../work/focusStops';
  import LL from '../../i18n/i18n-svelte';

  // The keys of a team's check-ins. What the page shows they act on by way of its own controls, so that a key can do
  // no more than the button it stands for. Check-ins are marked data-checkin-stop and their columns data-checkin-lane.
  interface Props {
    viewOnly?: boolean;
    /** whether the team's parking lot is on the page */
    parkingLot?: boolean;
    /** checks in, or edits the check-in already made on the day shown */
    onCheckIn: () => void;
    onStepDay: (by: 1 | -1) => void;
    onToday: () => void;
    onPickDay: () => void;
    onToggleFilter: () => void;
    onKudos: () => void;
  }

  let {
    viewOnly = false,
    parkingLot = false,
    onCheckIn,
    onStepDay,
    onToday,
    onPickDay,
    onToggleFilter,
    onKudos,
  }: Props = $props();

  const stops = () =>
    Array.from(document.querySelectorAll<HTMLElement>('[data-checkin-stop]')).filter(stop => stop.checkVisibility());
  const laneOf = (stop: HTMLElement) => stop.closest<HTMLElement>('[data-checkin-lane]') ?? stop;
  const focused = () => focusedStop(stops());
  const part = (selector: string) => document.querySelector<HTMLElement>(`[data-testid="${selector}"]`);

  // opens the comments of the focused check-in, and starts writing one
  async function comment() {
    const checkin = focused();
    const comments = () => checkin?.querySelector<HTMLElement>('[data-testid="checkin-comments-toggle"]');
    // a table row has its comments once it is expanded
    if (!comments()) {
      checkin?.querySelector<HTMLElement>('[data-checkin-toggle]')?.click();
      await tick();
    }
    comments()?.click();
    await tick();
    // once the dialog has taken the focus, or it would take it back from the field
    setTimeout(() => checkin?.querySelector<HTMLElement>('[data-testid="comment-add"]')?.click());
  }

  async function park() {
    const toggle = part('parking-lot-toggle');
    if (toggle?.getAttribute('aria-expanded') === 'false') {
      toggle.click();
    }
    const history = part('parking-lot-history-toggle');
    if (history?.getAttribute('aria-pressed') === 'true') {
      history.click();
    }
    await tick();
    focusElement(document.getElementById('parking-lot-new-title'));
  }

  const actions = $derived.by(() => {
    // the palette runs these once it has closed and given the focus back
    const page = { within: () => document.querySelector('[data-checkin-page]') };
    const keyOnly = { hidden: true };
    const found: PageAction[] = [];

    if (!viewOnly) {
      found.push({ ...page, id: 'checkin-check-in', key: 'c', label: $LL.checkinShortcutCheckIn(), run: onCheckIn });
      // listed here, and handled by the form itself
      found.push({
        ...keyOnly,
        id: 'checkin-save',
        key: 'Ctrl+Enter',
        label: $LL.checkinShortcutSave(),
        run: () => {},
        when: () => false,
      });
    }

    found.push(
      { ...page, id: 'checkin-day-previous', key: '[', label: $LL.checkinShortcutPreviousDay(), run: () => onStepDay(-1) },
      { ...page, id: 'checkin-day-next', key: ']', label: $LL.checkinShortcutNextDay(), run: () => onStepDay(1) },
      { ...page, id: 'checkin-today', key: 't', label: $LL.checkinShortcutToday(), run: onToday },
      { ...keyOnly, id: 'checkin-pick-day', key: 'd', label: $LL.checkinShortcutPickDay(), run: onPickDay },
      ...focusStopActions({
        stops,
        laneOf,
        id: 'checkin',
        labels: {
          next: $LL.checkinShortcutNext(),
          previous: $LL.checkinShortcutPrevious(),
          left: $LL.shortcutPreviousColumn(),
          right: $LL.shortcutNextColumn(),
        },
      }),
      {
        ...keyOnly,
        id: 'checkin-toggle',
        key: 'Enter',
        once: true,
        label: $LL.checkinShortcutToggle(),
        run: () => focused()?.querySelector<HTMLElement>('[data-checkin-toggle]')?.click(),
        // on a button within the check-in, Enter presses that button
        when: () => stops().includes(document.activeElement as HTMLElement),
      },
    );

    if (!viewOnly) {
      found.push({
        ...keyOnly,
        id: 'checkin-comment',
        key: 'm',
        once: true,
        label: $LL.checkinShortcutComment(),
        run: comment,
        when: () => focused() !== null,
      });
    }

    found.push(
      { ...page, id: 'checkin-filter', key: 'b', once: true, label: $LL.checkinShortcutFilter(), run: onToggleFilter },
      { ...page, id: 'checkin-kudos', key: 'u', label: $LL.checkinShortcutKudos(), run: onKudos },
    );

    if (parkingLot && !viewOnly) {
      found.push(
        { ...page, id: 'checkin-park', key: 'p', label: $LL.checkinShortcutPark(), run: park },
        {
          ...keyOnly,
          id: 'checkin-leave-field',
          key: 'Escape',
          label: $LL.shortcutLeaveField(),
          run: () => {},
          when: () => false,
        },
      );
    }

    found.push({ id: 'checkin-help', key: '?', label: $LL.shortcutHelp(), run: () => ($showShortcutHelp = true) });

    return found;
  });

  $effect(() => registerActions(actions));
  onDestroy(() => ($showShortcutHelp = false));

  function handleKeydown(event: KeyboardEvent) {
    const field = event.target as HTMLElement;
    if (
      event.key === 'Escape' &&
      !event.defaultPrevented &&
      !event.isComposing &&
      field.closest?.('[data-testid="parking-lot-add-form"]')
    ) {
      field.blur();
      return;
    }
    runShortcut(event, actions);
  }
</script>

<svelte:window onkeydown={handleKeydown} />
