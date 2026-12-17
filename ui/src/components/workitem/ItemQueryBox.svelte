<script lang="ts">
  import { untrack } from 'svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { maxQueryLength } from './itemFilters';
  import { applySuggestion, suggestQuery, type QuerySource, type QuerySuggestions } from './itemQuery';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** the query as it was last run, which the box takes over when it changes from outside */
    value: string;
    /** what the box completes names from */
    source: QuerySource;
    /** what the server said was wrong with the query, shown beneath it */
    error?: string;
    onRun: (query: string) => void;
  }

  let { value, source, error = '', onRun }: Props = $props();

  // the query is written in a box that offers what can come next
  let text = $state(untrack(() => value));
  let input: HTMLTextAreaElement | undefined = $state();
  let suggestions = $state<QuerySuggestions | null>(null);
  let activeOption = $state(0);

  // a view or a cleared filter changes the query from outside
  $effect(() => {
    text = value;
  });

  function updateSuggestions() {
    suggestions = suggestQuery(text, input?.selectionStart ?? text.length, source);
    activeOption = 0;
  }

  function choose(option: string) {
    if (!suggestions) return;
    const next = applySuggestion(text, suggestions, option);
    text = next.text;
    suggestions = null;
    input?.focus();
    // the caret can only be set once the box holds the text
    requestAnimationFrame(() => input?.setSelectionRange(next.caret, next.caret));
  }

  function handleKey(event: KeyboardEvent) {
    // a long query takes more lines, so Enter runs it and Shift+Enter starts a new line
    if (event.key === 'Enter' && !event.shiftKey && (!suggestions || activeOption === 0)) {
      event.preventDefault();
      input?.form?.requestSubmit();
      return;
    }
    if (!suggestions) return;
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      const count = suggestions.options.length;
      activeOption = (activeOption + (event.key === 'ArrowDown' ? 1 : count - 1)) % count;
    } else if (event.key === 'Tab' || event.key === 'Enter') {
      event.preventDefault();
      choose(suggestions.options[activeOption]);
    } else if (event.key === 'Escape') {
      suggestions = null;
    }
  }

  function handleSubmit(event: Event) {
    event.preventDefault();
    suggestions = null;
    onRun(text.trim());
  }
</script>

<form onsubmit={handleSubmit} role="search" aria-label={$LL.workItemQuery()}>
  <div class="flex gap-2">
    <div class="relative grow">
      <textarea
        bind:this={input}
        bind:value={text}
        rows="2"
        role="combobox"
        aria-label={$LL.workItemQuery()}
        aria-expanded={suggestions !== null}
        aria-controls="item-query-suggestions"
        aria-autocomplete="list"
        aria-invalid={error !== ''}
        aria-describedby="item-query-help"
        autocomplete="off"
        spellcheck="false"
        maxlength={maxQueryLength}
        placeholder={$LL.workItemQueryPlaceholder()}
        class="block w-full resize-y rounded-lg bg-gray-100 px-5 py-3 font-mono text-base text-gray-900 outline-none transition-all duration-300 focus:ring-2 focus:ring-purple-500 dark:bg-gray-700 dark:text-white dark:focus:ring-purple-400 {error
          ? 'ring-2 ring-red-500'
          : ''}"
        oninput={updateSuggestions}
        onclick={updateSuggestions}
        onkeydown={handleKey}
        onblur={() => setTimeout(() => (suggestions = null), 150)}
        data-testid="item-filter-query"
      ></textarea>
      {#if suggestions}
        <ul
          id="item-query-suggestions"
          role="listbox"
          aria-label={$LL.workItemQuerySuggestions()}
          class="absolute z-20 mt-1 max-h-64 w-full overflow-auto rounded-lg border border-gray-300 bg-white py-1 shadow-lg dark:border-gray-600 dark:bg-gray-800"
          data-testid="item-query-suggestions"
        >
          {#each suggestions.options as option, index (option)}
            <li
              role="option"
              aria-selected={index === activeOption}
              class="cursor-pointer px-4 py-1.5 font-mono text-sm text-gray-900 dark:text-gray-100 {index === activeOption
                ? 'bg-blue-100 dark:bg-blue-900/50'
                : 'hover:bg-gray-100 dark:hover:bg-gray-700'}"
              onmousedown={(event: MouseEvent) => {
                event.preventDefault();
                choose(option);
              }}
            >
              {option}
            </li>
          {/each}
        </ul>
      {/if}
    </div>
    <HollowButton type="submit" color="blue" testid="item-filter-query-run">{$LL.workItemQueryRun()}</HollowButton>
  </div>
  {#if error}
    <p class="mt-1 text-sm font-semibold text-red-600 dark:text-red-400" role="alert" data-testid="item-query-error">
      {error}
    </p>
  {:else}
    <p id="item-query-help" class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.workItemQueryHelp()}</p>
  {/if}
</form>
