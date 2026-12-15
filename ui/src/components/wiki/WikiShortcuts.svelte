<script lang="ts">
  import { onDestroy } from 'svelte';
  import { registerActions, runShortcut, showShortcutHelp, type PageAction } from '../work/shortcuts';
  import LL from '../../i18n/i18n-svelte';

  // The keys of a wiki. What a person can't do is left out, so that it isn't offered, and the ones that follow the page
  // being read are left out while a page is being written.
  interface Props {
    /** a page is open to read */
    hasPage: boolean;
    canWrite: boolean;
    /** a page is being written */
    writing: boolean;
    /** the page being written can be saved now */
    canSave: boolean;
    /** whether the page open is watched, null while it isn't known and nothing can be done */
    watching: boolean | null;
    onEdit: () => void;
    onAddSubpage: () => void;
    onSave: () => void;
    onNext: () => void;
    onPrevious: () => void;
    onComment: () => void;
    onWatch: () => void;
  }

  let {
    hasPage,
    canWrite,
    writing,
    canSave,
    watching,
    onEdit,
    onAddSubpage,
    onSave,
    onNext,
    onPrevious,
    onComment,
    onWatch,
  }: Props = $props();

  const actions = $derived.by(() => {
    // the palette runs these once it has closed and given the focus back
    const page = { within: () => document.querySelector('[data-wiki]') };
    const found: PageAction[] = [];

    if (writing) {
      // read by the handler below, as keys with Ctrl or Command aren't the single keys that shortcuts take
      found.push({
        ...page,
        id: 'wiki-save',
        key: 'Ctrl+Enter',
        label: $LL.wikiShortcutSave(),
        hidden: true,
        run: () => {},
        when: () => false,
      });
    } else {
      found.push(
        { ...page, id: 'wiki-next', key: 'j', label: $LL.wikiShortcutNext(), run: onNext },
        { ...page, id: 'wiki-previous', key: 'k', label: $LL.wikiShortcutPrevious(), run: onPrevious },
      );
      if (hasPage) {
        if (canWrite) {
          found.push(
            { ...page, id: 'wiki-edit', key: 'e', once: true, label: $LL.wikiShortcutEdit(), run: onEdit },
            { ...page, id: 'wiki-add-subpage', key: 'n', once: true, label: $LL.wikiShortcutAddSubpage(), run: onAddSubpage },
            { ...page, id: 'wiki-comment', key: 'm', once: true, label: $LL.wikiShortcutComment(), run: onComment },
          );
        }
        if (watching !== null) {
          found.push({
            ...page,
            id: 'wiki-watch',
            key: 'w',
            once: true,
            label: watching ? $LL.wikiUnwatch() : $LL.wikiWatch(),
            run: onWatch,
          });
        }
      }
    }
    found.push({ id: 'wiki-help', key: '?', label: $LL.shortcutHelp(), run: () => ($showShortcutHelp = true) });

    return found;
  });

  $effect(() => registerActions(actions));
  onDestroy(() => ($showShortcutHelp = false));

  function handleKeydown(event: KeyboardEvent) {
    if (event.defaultPrevented) {
      return;
    }
    // saves from inside the editor too, which is where the hands are
    if (writing && event.key === 'Enter' && (event.ctrlKey || event.metaKey) && !event.altKey && !event.isComposing) {
      event.preventDefault();
      if (canSave) {
        onSave();
      }
      return;
    }
    runShortcut(event, actions);
  }
</script>

<svelte:window onkeydown={handleKeydown} />
