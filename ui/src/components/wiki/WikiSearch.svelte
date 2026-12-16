<script lang="ts">
  import { onDestroy } from 'svelte';
  import { Search, SlidersHorizontal, X } from '@lucide/svelte';
  import SnippetText from './SnippetText.svelte';
  import WikiVerifyBadge from './WikiVerifyBadge.svelte';
  import { linkFinder, linkTargetPath, linkTargetText, type LinkTarget } from '../forms/linkTargets';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiQuestionSummary, WikiSearchResult } from '../../types/wiki';

  // Searches the pages of one wiki. What it finds takes the place of the page tree while there is something searched
  // for. Words that start with # are labels.
  interface Props {
    /** the API of whose wiki it is, such as /api/projects/{id} */
    apiPrefix: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    /** who can own a page, to find those a person owns */
    people: { id: string; name: string }[];
    xfetch: ApiClient;
    notifications: NotificationService;
    /** whether results are showing, which the page tree gives way to */
    onSearching: (searching: boolean) => void;
  }

  let { apiPrefix, basePath, people, xfetch, notifications, onSearching }: Props = $props();

  const PAUSE = 300;
  const LIMIT = 20;

  let query = $state('');
  let ownerId = $state('');
  let changedFrom = $state('');
  let changedTo = $state('');
  let approval = $state('');
  let filtering = $state(false);
  let results = $state.raw<WikiSearchResult[] | null>(null);
  let count = $state(0);
  // the questions with the words too, which the other things searched by don't apply to
  let questions = $state.raw<WikiQuestionSummary[]>([]);
  // the work items, retros, storyboards and poker games with the words, which can be opened from the wiki's links
  let linked = $state.raw<LinkTarget[]>([]);
  let timer: ReturnType<typeof setTimeout> | undefined;
  // answers come back in any order, and only the last one asked for is shown
  let asked = 0;

  const narrowed = $derived(!!ownerId || !!changedFrom || !!changedTo || !!approval);
  const wanted = $derived(!!query.trim() || narrowed);

  function search() {
    const ask = ++asked;
    const params = new URLSearchParams({ limit: String(LIMIT) });
    if (query.trim()) {
      params.set('q', query.trim());
    }
    if (ownerId) {
      params.set('ownerId', ownerId);
    }
    if (changedFrom) {
      params.set('changedFrom', changedFrom);
    }
    if (changedTo) {
      params.set('changedTo', changedTo);
    }
    if (approval) {
      params.set('approval', approval);
    }
    const words = query.trim();
    if (words && !narrowed) {
      xfetch(`${apiPrefix}/wiki/questions?${new URLSearchParams({ q: words, limit: '5' })}`)
        .then(res => res.json())
        .then(result => {
          if (ask === asked) {
            questions = result.data ?? [];
          }
        })
        // pages are still found
        .catch(() => (questions = []));
      linkFinder(xfetch)(words)
        .then(targets => {
          if (ask === asked) {
            linked = targets;
          }
        })
        // pages are still found
        .catch(() => (linked = []));
    } else {
      questions = [];
      linked = [];
    }
    xfetch(`${apiPrefix}/wiki/search?${params}`)
      .then(res => res.json())
      .then(result => {
        if (ask === asked) {
          results = result.data ?? [];
          count = result.meta?.count ?? results?.length ?? 0;
        }
      })
      .catch(() => {
        if (ask === asked) {
          notifications.danger($LL.wikiSearchError());
        }
      });
  }

  $effect(() => {
    // read here so that a change to any of them is a new search
    query, ownerId, changedFrom, changedTo, approval;
    clearTimeout(timer);
    if (!wanted) {
      asked++;
      results = null;
      questions = [];
      linked = [];
      onSearching(false);
      return;
    }
    onSearching(true);
    timer = setTimeout(search, PAUSE);
  });

  onDestroy(() => {
    clearTimeout(timer);
    onSearching(false);
  });

  function clear() {
    query = '';
    ownerId = '';
    changedFrom = '';
    changedTo = '';
    approval = '';
  }

  const field =
    'w-full rounded border border-gray-300 bg-white p-1 text-sm dark:border-gray-600 dark:bg-gray-800 dark:text-white';
</script>

<div class="mb-3" role="search">
  <div class="flex items-center gap-1">
    <div class="relative min-w-0 flex-1">
      <Search class="pointer-events-none absolute start-2 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-500" aria-hidden="true" />
      <input
        type="search"
        class="{field} ps-8"
        placeholder={$LL.wikiSearch()}
        aria-label={$LL.wikiSearch()}
        bind:value={query}
        onkeydown={event => event.key === 'Escape' && wanted && (event.stopPropagation(), clear())}
        data-testid="wiki-search"
      />
    </div>
    <button
      type="button"
      class="rounded p-1.5 hover:bg-gray-200 dark:hover:bg-gray-700 {narrowed ? 'bg-indigo-100 dark:bg-indigo-900' : ''}"
      aria-label={$LL.wikiSearchFilters()}
      aria-expanded={filtering}
      onclick={() => (filtering = !filtering)}
      data-testid="wiki-search-filters"
    >
      <SlidersHorizontal class="h-4 w-4" aria-hidden="true" />
    </button>
  </div>
  {#if filtering}
    <div class="mt-2 space-y-2 rounded border border-gray-300 p-2 text-sm dark:border-gray-600" data-testid="wiki-search-filter-panel">
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.wikiSearchOwner()}</span>
        <select class={field} bind:value={ownerId} data-testid="wiki-search-owner">
          <option value="">{$LL.wikiSearchAnyone()}</option>
          {#each people as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </select>
      </label>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.wikiSearchFrom()}</span>
        <input type="date" class={field} bind:value={changedFrom} max={changedTo || undefined} data-testid="wiki-search-from" />
      </label>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.wikiSearchTo()}</span>
        <input type="date" class={field} bind:value={changedTo} min={changedFrom || undefined} data-testid="wiki-search-to" />
      </label>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.wikiApprovalFilter()}</span>
        <select class={field} bind:value={approval} data-testid="wiki-search-approval">
          <option value="">{$LL.wikiApprovalAny()}</option>
          <option value="draft">{$LL.wikiApprovalStatusDraft()}</option>
          <option value="in_review">{$LL.wikiApprovalStatusInReview()}</option>
          <option value="approved">{$LL.wikiApprovalStatusApproved()}</option>
          <option value="changes_requested">{$LL.wikiApprovalStatusChangesRequested()}</option>
        </select>
      </label>
      <p class="text-gray-500 dark:text-gray-400">{$LL.wikiSearchHint()}</p>
    </div>
  {/if}
</div>

{#if wanted}
  <section aria-label={$LL.wikiSearch()} data-testid="wiki-search-results">
    <div class="mb-1 flex items-center justify-between px-2">
      <span class="text-sm text-gray-500 dark:text-gray-400" role="status">
        {#if results}{$LL.wikiSearchCount({ count })}{/if}
      </span>
      <button
        type="button"
        class="flex items-center gap-1 rounded p-1 text-sm hover:bg-gray-200 dark:hover:bg-gray-700"
        onclick={clear}
        data-testid="wiki-search-clear"
      >
        <X class="h-4 w-4" aria-hidden="true" />
        {$LL.wikiSearchClear()}
      </button>
    </div>
    {#if results?.length}
      <ul>
        {#each results as found (found.id)}
          <li>
            <a
              class="block break-words rounded px-2 py-1 hover:bg-gray-200 dark:hover:bg-gray-700"
              href="{basePath}/{found.id}"
              data-testid="wiki-search-result"
            >
              <span class="block font-medium">{found.title}<WikiVerifyBadge status={found.verification} compact /></span>
              {#if found.snippet}
                <SnippetText text={found.snippet} class="block text-sm text-gray-600 dark:text-gray-400" />
              {/if}
            </a>
          </li>
        {/each}
      </ul>
    {:else if results && !questions.length && !linked.length}
      <p class="px-2 text-gray-500 dark:text-gray-400">{$LL.wikiSearchNone()}</p>
    {/if}
    {#if linked.length}
      <h3 class="mt-2 px-2 text-sm font-semibold text-gray-600 dark:text-gray-400">{$LL.wikiSearchLinked()}</h3>
      <ul>
        {#each linked as found (`${found.kind}-${found.id}`)}
          <li>
            <a
              class="block break-words rounded px-2 py-1 hover:bg-gray-200 dark:hover:bg-gray-700"
              href={linkTargetPath(found)}
              data-testid="wiki-search-linked"
            >
              <span class="block font-medium">{linkTargetText(found)}</span>
              <span class="block text-sm text-gray-600 dark:text-gray-400">
                {found.kind === 'item'
                  ? $LL.linkKindItem()
                  : found.kind === 'retro'
                    ? $LL.linkKindRetro()
                    : found.kind === 'storyboard'
                      ? $LL.linkKindStoryboard()
                      : $LL.linkKindGame()}
              </span>
            </a>
          </li>
        {/each}
      </ul>
    {/if}
    {#if questions.length}
      <h3 class="mt-2 px-2 text-sm font-semibold text-gray-600 dark:text-gray-400">{$LL.wikiQuestions()}</h3>
      <ul>
        {#each questions as found (found.id)}
          <li>
            <a
              class="block break-words rounded px-2 py-1 hover:bg-gray-200 dark:hover:bg-gray-700"
              href="{basePath}/questions?question={found.id}"
              data-testid="wiki-search-question"
            >
              <span class="block font-medium">{found.title}</span>
              <span class="block text-sm text-gray-600 dark:text-gray-400">
                {$LL.wikiQuestionAnswerCount({ count: found.answerCount })}
              </span>
            </a>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
