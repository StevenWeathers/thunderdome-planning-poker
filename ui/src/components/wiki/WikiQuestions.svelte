<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { Check, Lock, Search } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import WikiQuestionForm from './WikiQuestionForm.svelte';
  import WikiQuestionView from './WikiQuestionView.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    WikiLabel,
    WikiPageSummary,
    WikiQuestionFilter,
    WikiQuestionInput,
    WikiQuestionSummary,
  } from '../../types/wiki';

  // The questions asked in a wiki, which can be filtered and searched, and asked. A question that is open is part of
  // the address, so that it can be linked to.
  interface Props {
    /** the API of the wiki, such as /api/teams/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    canWrite: boolean;
    isAdmin: boolean;
    pages: WikiPageSummary[] | null;
    labels: WikiLabel[];
    people?: { id: string; name: string }[];
    uploadImage?: (file: File) => Promise<string>;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { wikiPath, basePath, canWrite, isAdmin, pages, labels, people = [], uploadImage, xfetch, notifications }: Props =
    $props();

  const PAUSE = 300;
  const LIMIT = 100;
  const here = () => `${basePath}/questions`;

  // what the address says is open, asked or being asked about a page
  const fromAddress = () => {
    const query = new URLSearchParams(window.location.search);

    return { open: query.get('question') ?? '', asking: query.has('ask'), page: query.get('page') ?? '' };
  };
  const first = fromAddress();
  let openId = $state(first.open);
  let asking = $state(untrack(() => first.asking && canWrite));
  let askPage = $state(first.page);

  let filter = $state<WikiQuestionFilter>('all');
  let search = $state('');
  let label = $state('');
  let questions = $state.raw<WikiQuestionSummary[] | null>(null);
  let count = $state(0);
  let timer: ReturnType<typeof setTimeout> | undefined;
  // answers come back in any order, and only the last one asked for is shown
  let asked = 0;

  const labelName = (id: string) => labels.find(other => other.id === id)?.name ?? '';

  function load() {
    const request = ++asked;
    const query = new URLSearchParams({ limit: String(LIMIT) });
    if (filter !== 'all') {
      query.set('filter', filter);
    }
    // a label is searched as the word that starts with #, with its spaces dashed
    const words = [search.trim(), label ? `#${label.toLowerCase().replaceAll(' ', '-')}` : ''].filter(Boolean).join(' ');
    if (words) {
      query.set('q', words);
    }
    xfetch(`${wikiPath}/questions?${query}`)
      .then(res => res.json())
      .then(result => {
        if (request === asked) {
          questions = result.data ?? [];
          count = result.meta?.count ?? questions?.length ?? 0;
        }
      })
      .catch(() => {
        if (request === asked) {
          notifications.danger($LL.wikiQuestionLoadError());
        }
      });
  }

  // a change to what is asked for is a new search, after a pause for what is being typed
  $effect(() => {
    filter, search, label;
    clearTimeout(timer);
    timer = setTimeout(load, PAUSE);
  });

  function show(id: string) {
    openId = id;
    asking = false;
    window.history.pushState(window.history.state, '', id ? `${here()}?question=${id}` : here());
  }

  function ask(page = '') {
    asking = true;
    askPage = page;
    openId = '';
    window.history.pushState(window.history.state, '', `${here()}?ask=1${page ? `&page=${page}` : ''}`);
  }

  // the back and forward buttons
  function onPopState() {
    const found = fromAddress();
    openId = found.open;
    asking = found.asking && canWrite;
    askPage = found.page;
  }

  onMount(() => window.addEventListener('popstate', onPopState));
  onDestroy(() => {
    clearTimeout(timer);
    window.removeEventListener('popstate', onPopState);
  });

  function post(input: WikiQuestionInput) {
    return xfetch(`${wikiPath}/questions`, { method: 'POST', body: input })
      .then(res => res.json())
      .then(result => {
        load();
        show(result.data.id);
      })
      .catch(() => {
        notifications.danger($LL.wikiQuestionError());
        return Promise.reject();
      });
  }

  function open(event: MouseEvent, id: string) {
    // a click that opens a new tab is left to the browser
    if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) {
      return;
    }
    event.preventDefault();
    show(id);
  }

  const filters: { id: WikiQuestionFilter; name: () => string }[] = [
    { id: 'all', name: () => $LL.wikiQuestionFilterAll() },
    { id: 'unanswered', name: () => $LL.wikiQuestionFilterUnanswered() },
    { id: 'answered', name: () => $LL.wikiQuestionFilterAnswered() },
    { id: 'mine', name: () => $LL.wikiQuestionFilterMine() },
  ];
  const day = (date: string) => new Date(date).toLocaleDateString();
  const field =
    'w-full rounded border border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800 dark:text-white';
</script>

{#if openId}
  <WikiQuestionView
    {wikiPath}
    {basePath}
    questionId={openId}
    {canWrite}
    {isAdmin}
    {pages}
    {labels}
    {people}
    {uploadImage}
    {xfetch}
    {notifications}
    onBack={() => show('')}
    onChanged={load}
  />
{:else if asking}
  <section aria-label={$LL.wikiQuestionAsk()} class="space-y-3">
    <h2 class="text-2xl font-semibold dark:text-white">{$LL.wikiQuestionAsk()}</h2>
    <WikiQuestionForm
      initial={{ pageId: askPage }}
      {pages}
      {labels}
      {people}
      {uploadImage}
      submitLabel={$LL.wikiQuestionPost()}
      onSubmit={post}
      onCancel={() => show('')}
    />
  </section>
{:else}
  <section aria-label={$LL.wikiQuestions()} data-testid="wiki-questions">
    <div class="mb-1 flex flex-wrap items-center justify-between gap-2">
      <h2 class="text-2xl font-semibold dark:text-white">{$LL.wikiQuestions()}</h2>
      {#if canWrite}
        <SolidButton onClick={() => ask()} testid="wiki-question-ask">{$LL.wikiQuestionAsk()}</SolidButton>
      {/if}
    </div>
    <p class="mb-3 text-gray-600 dark:text-gray-400">{$LL.wikiQuestionsHint()}</p>

    <div class="mb-3 flex flex-wrap items-center gap-2" role="group" aria-label={$LL.wikiQuestions()}>
      {#each filters as option (option.id)}
        <button
          type="button"
          class="rounded-full border px-3 py-1 text-sm {filter === option.id
            ? 'border-indigo-600 bg-indigo-600 text-white dark:border-yellow-400 dark:bg-yellow-400 dark:text-gray-900'
            : 'border-gray-300 hover:bg-gray-200 dark:border-gray-600 dark:hover:bg-gray-700'}"
          aria-pressed={filter === option.id}
          onclick={() => (filter = option.id)}
          data-testid="wiki-question-filter-{option.id}"
        >
          {option.name()}
        </button>
      {/each}
    </div>

    <div class="mb-4 grid gap-2 md:grid-cols-[1fr_16rem]">
      <div class="relative">
        <Search class="pointer-events-none absolute start-2 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-500" aria-hidden="true" />
        <input
          type="search"
          class="{field} ps-8"
          placeholder={$LL.wikiQuestionSearch()}
          aria-label={$LL.wikiQuestionSearch()}
          bind:value={search}
          data-testid="wiki-question-search"
        />
      </div>
      {#if labels.length}
        <SelectInput bind:value={label} aria-label={$LL.wikiQuestionLabels()} data-testid="wiki-question-label-filter">
          <option value="">{$LL.wikiQuestionAnyLabel()}</option>
          {#each labels as option (option.id)}
            <option value={option.name}>{option.name}</option>
          {/each}
        </SelectInput>
      {/if}
    </div>

    {#if questions === null}
      <p class="text-gray-500 dark:text-gray-400">…</p>
    {:else if questions.length === 0}
      <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-questions-none">
        {search.trim() || label || filter !== 'all' ? $LL.wikiQuestionNoneFound() : $LL.wikiQuestionNone()}
      </p>
    {:else}
      <ul class="divide-y divide-gray-200 rounded-lg bg-white shadow dark:divide-gray-700 dark:bg-gray-800">
        {#each questions as found (found.id)}
          <li data-testid="wiki-question-row" data-answered={found.answerCount > 0} data-accepted={found.accepted}>
            <a
              class="block p-3 hover:bg-gray-100 dark:hover:bg-gray-700"
              href="{here()}?question={found.id}"
              onclick={event => open(event, found.id)}
            >
              <span class="flex flex-wrap items-center gap-2">
                <span class="break-words font-semibold text-blue-700 dark:text-sky-400">{found.title}</span>
                {#if found.accepted}
                  <span class="inline-flex items-center gap-1 text-sm text-green-700 dark:text-green-400">
                    <Check class="h-4 w-4" aria-hidden="true" />
                    {$LL.wikiQuestionAccepted()}
                  </span>
                {/if}
                {#if found.closed}
                  <span class="inline-flex items-center gap-1 text-sm text-gray-600 dark:text-gray-400">
                    <Lock class="h-4 w-4" aria-hidden="true" />
                    {$LL.wikiQuestionClosed()}
                  </span>
                {/if}
              </span>
              <span class="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
                <span>{$LL.wikiQuestionAnswerCount({ count: found.answerCount })}</span>
                <span>{$LL.wikiQuestionAskedBy({ name: found.askerName || '—', date: day(found.createdDate) })}</span>
                {#if found.pageTitle}<span>{found.pageTitle}</span>{/if}
                {#each found.labelIds as id (id)}
                  {#if labelName(id)}
                    <span class="rounded bg-gray-200 px-2 dark:bg-gray-700">{labelName(id)}</span>
                  {/if}
                {/each}
              </span>
            </a>
          </li>
        {/each}
      </ul>
      {#if count > questions.length}
        <p class="mt-2 text-sm text-gray-500 dark:text-gray-400">{questions.length} / {count}</p>
      {/if}
    {/if}
  </section>
{/if}
