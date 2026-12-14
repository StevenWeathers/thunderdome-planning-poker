<script lang="ts">
  import { onDestroy } from 'svelte';
  import { registerActions, runShortcut, showShortcutHelp, type PageAction } from '../work/shortcuts';
  import { focusedStop, focusElement, focusStopActions } from '../work/focusStops';
  import LL from '../../i18n/i18n-svelte';

  // The keys of a team health check. The questions, or once closed their results, are marked data-healthcheck-stop.
  interface Props {
    /** whether the response form is on the page */
    answering?: boolean;
  }

  let { answering = false }: Props = $props();

  const stops = () => Array.from(document.querySelectorAll<HTMLElement>('[data-healthcheck-stop]'));
  const focused = () => focusedStop(stops());
  const inFocused = <T extends HTMLElement>(selector: string) =>
    Array.from(focused()?.querySelectorAll<T>(selector) ?? []);

  const actions = $derived.by(() => {
    const keyOnly = { hidden: true };
    const onQuestion = { ...keyOnly, once: true, when: () => focused() !== null };

    // only J and K, as the arrows choose among a question's ratings and trends
    const found: PageAction[] = focusStopActions({
      stops,
      laneOf: stop => stop,
      id: 'healthcheck',
      labels: {
        next: $LL.healthCheckShortcutNext(),
        previous: $LL.healthCheckShortcutPrevious(),
        left: '',
        right: '',
      },
    }).filter(action => action.key === 'j' || action.key === 'k');

    if (answering) {
      [$LL.healthCheckRatingGreen(), $LL.healthCheckRatingYellow(), $LL.healthCheckRatingRed()].forEach(
        (rating, at) =>
          found.push({
            ...onQuestion,
            id: `healthcheck-rate-${at + 1}`,
            key: String(at + 1),
            label: $LL.healthCheckShortcutRate({ rating }),
            run: () => inFocused<HTMLInputElement>('input[name^="rating-"]')[at]?.click(),
          }),
      );
      found.push(
        {
          ...onQuestion,
          id: 'healthcheck-comment',
          key: 'm',
          label: $LL.healthCheckShortcutComment(),
          run: () => focusElement(inFocused('textarea')[0]),
        },
        // listed here, and handled by the form and the comment box themselves
        {
          ...keyOnly,
          id: 'healthcheck-leave-field',
          key: 'Escape',
          label: $LL.shortcutLeaveField(),
          run: () => {},
          when: () => false,
        },
        {
          ...keyOnly,
          id: 'healthcheck-submit',
          key: 'Ctrl+Enter',
          label: $LL.healthCheckShortcutSubmit(),
          run: () => {},
          when: () => false,
        },
      );
    }

    found.push({ id: 'healthcheck-help', key: '?', label: $LL.shortcutHelp(), run: () => ($showShortcutHelp = true) });

    return found;
  });

  $effect(() => registerActions(actions));
  onDestroy(() => ($showShortcutHelp = false));

  function handleKeydown(event: KeyboardEvent) {
    const field = event.target as HTMLElement;
    if (event.key === 'Escape' && !event.defaultPrevented && !event.isComposing && field.tagName === 'TEXTAREA') {
      // back to its question, so that J goes on from there
      const question = stops().find(stop => stop.contains(field));
      if (question) {
        focusElement(question);
        return;
      }
    }
    runShortcut(event, actions);
  }
</script>

<svelte:window onkeydown={handleKeydown} />
