<script lang="ts">
  import { onDestroy } from 'svelte';
  import { registerActions, runShortcut, showShortcutHelp, type PageAction } from '../work/shortcuts';
  import LL from '../../i18n/i18n-svelte';

  // The keys of a retro. They act by way of the controls on the board, so that a key can do no more than the button it
  // stands for. Cards and groups that can be moved between are marked data-retro-stop.
  interface Props {
    phase: string;
    isFacilitator?: boolean;
    viewOnly?: boolean;
    /** whether the board is on the page, rather than the results of a finished retro */
    boardShown?: boolean;
    columnCount?: number;
    onNextPhase?: () => void;
    onPreviousPhase?: () => void;
  }

  let {
    phase,
    isFacilitator = false,
    viewOnly = false,
    boardShown = true,
    columnCount = 0,
    onNextPhase = () => {},
    onPreviousPhase = () => {},
  }: Props = $props();

  const board = () => document.querySelector<HTMLElement>('[data-retro-board]');
  const all = (selector: string) => Array.from(board()?.querySelectorAll<HTMLElement>(selector) ?? []);

  // groups are moved between where the board shows them, cards otherwise
  const stops = () => {
    const kind = phase === 'brainstorm' || phase === 'group' ? 'card' : 'group';

    return all(`[data-retro-stop="${kind}"]`).filter(
      stop => !stop.inert && stop.checkVisibility() && !stop.parentElement?.closest(`[data-retro-stop="${kind}"]`),
    );
  };
  const focused = () => stops().find(stop => stop.contains(document.activeElement)) ?? null;

  function focus(element: HTMLElement | undefined) {
    element?.focus();
    element?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }

  function step(by: 1 | -1) {
    const found = stops();
    const current = focused();
    const index = current ? found.indexOf(current) : -1;
    if (index < 0) {
      focus(found.at(by > 0 ? 0 : -1));
      return;
    }
    focus(found[Math.min(Math.max(index + by, 0), found.length - 1)]);
  }

  const laneOf = (stop: HTMLElement) => stop.closest<HTMLElement>('[data-retro-lane]') ?? stop;

  // to the same place in the next column that way, or the next group
  function across(arrow: 1 | -1) {
    const current = focused();
    if (!current) {
      return;
    }
    const found = stops();
    const lanes = [...new Set(found.map(laneOf))];
    const lane = laneOf(current);
    // right to left, the columns run the other way
    const by = getComputedStyle(lane).direction === 'rtl' ? -arrow : arrow;
    const next = lanes[lanes.indexOf(lane) + by];
    if (!next) {
      return;
    }
    const row = found.filter(stop => laneOf(stop) === lane).indexOf(current);
    const inNext = found.filter(stop => laneOf(stop) === next);
    focus(inNext[Math.min(row, inNext.length - 1)]);
  }

  const writeIn = (column: number) => focus(all('[data-retro-column] textarea')[column]);
  // a disabled button ignores the click, as it does from a mouse
  const press = (element: HTMLElement | null | undefined) => element?.click();
  const vote = (way: 'add' | 'remove') => press(focused()?.querySelector<HTMLElement>(`[data-vote="${way}"]`));

  // looks at the group before or after the one shown, which for the facilitator brings everyone to it
  function discuss(by: 1 | -1) {
    const groups = all('[data-retro-discuss]');
    const shown = groups.findIndex(group => group.getAttribute('aria-current') === 'true');
    press(groups[shown + by]);
  }

  const actions = $derived.by(() => {
    const takesPart = !viewOnly;
    // the palette runs these once it has closed and given the focus back
    const fromPalette = { within: board };
    const keyOnly = { hidden: true };
    const found: PageAction[] = [];

    if (boardShown && phase === 'brainstorm' && takesPart && columnCount > 0) {
      found.push({
        ...fromPalette,
        id: 'retro-add-feedback',
        key: 'n',
        label: $LL.retroShortcutAddFeedback(),
        run: () => writeIn(0),
      });
      for (let column = 0; column < Math.min(columnCount, 9); column++) {
        found.push({
          ...keyOnly,
          id: `retro-column-${column + 1}`,
          key: `${column + 1}`,
          label: $LL.retroShortcutColumn(),
          run: () => writeIn(column),
        });
      }
      found.push({
        ...fromPalette,
        id: 'retro-ready',
        key: 'r',
        once: true,
        label: $LL.retroShortcutReady(),
        run: () => press(board()?.querySelector<HTMLElement>('[data-retro-ready]')),
      });
    }

    if (boardShown && phase === 'discuss') {
      const group = { ...keyOnly, once: true };
      found.push(
        { ...group, id: 'retro-group-next', key: 'j', label: $LL.retroShortcutNextGroup(), run: () => discuss(1) },
        {
          ...group,
          id: 'retro-group-previous',
          key: 'k',
          label: $LL.retroShortcutPreviousGroup(),
          run: () => discuss(-1),
        },
      );
    } else if (boardShown && phase !== 'intro') {
      // the arrows are left to scroll the page until a card or group has the focus
      const onStop = { ...keyOnly, when: () => focused() !== null };
      const next = { label: $LL.retroShortcutNext(), run: () => step(1) };
      const previous = { label: $LL.retroShortcutPrevious(), run: () => step(-1) };
      found.push(
        { ...keyOnly, ...next, id: 'retro-next', key: 'j' },
        { ...onStop, ...next, id: 'retro-next-arrow', key: 'ArrowDown' },
        { ...keyOnly, ...previous, id: 'retro-previous', key: 'k' },
        { ...onStop, ...previous, id: 'retro-previous-arrow', key: 'ArrowUp' },
        { ...onStop, id: 'retro-left', key: 'ArrowLeft', label: $LL.shortcutPreviousColumn(), run: () => across(-1) },
        { ...onStop, id: 'retro-right', key: 'ArrowRight', label: $LL.shortcutNextColumn(), run: () => across(1) },
      );
    }

    if (boardShown && phase === 'vote' && takesPart) {
      const onGroup = { ...keyOnly, once: true, when: () => focused() !== null };
      found.push(
        { ...onGroup, id: 'retro-vote', key: 'v', label: $LL.retroShortcutVote(), run: () => vote('add') },
        { ...onGroup, id: 'retro-unvote', key: 'Shift+v', label: $LL.retroShortcutUnvote(), run: () => vote('remove') },
      );
    }

    if (boardShown && (phase === 'discuss' || phase === 'action') && takesPart) {
      found.push({
        ...fromPalette,
        id: 'retro-add-action',
        key: 'a',
        label: $LL.retroShortcutAddAction(),
        run: () => focus(board()?.querySelector<HTMLElement>('#actionItem') ?? undefined),
      });
    }

    if (boardShown && takesPart && (phase === 'brainstorm' || phase === 'discuss' || phase === 'action')) {
      // listed here, and handled below, as keys are otherwise left to the field being typed in
      found.push({
        ...keyOnly,
        id: 'retro-leave-field',
        key: 'Escape',
        label: $LL.retroShortcutLeaveField(),
        run: () => {},
        when: () => false,
      });
    }

    if (isFacilitator) {
      const move = { ...fromPalette, once: true };
      if (phase !== 'intro') {
        found.push({
          ...move,
          id: 'retro-phase-previous',
          key: '[',
          label: $LL.retroShortcutPreviousPhase(),
          run: onPreviousPhase,
        });
      }
      if (phase !== 'completed') {
        found.push({
          ...move,
          id: 'retro-phase-next',
          key: ']',
          label: $LL.retroShortcutNextPhase(),
          run: onNextPhase,
        });
      }
    }

    found.push({ id: 'retro-help', key: '?', label: $LL.shortcutHelp(), run: () => ($showShortcutHelp = true) });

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
      field.matches?.('[data-retro-column] textarea, #actionItem')
    ) {
      field.blur();
      return;
    }
    runShortcut(event, actions);
  }
</script>

<svelte:window onkeydown={handleKeydown} />
