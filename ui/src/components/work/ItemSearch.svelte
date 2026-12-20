<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte';
  import { BookOpen } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import { wikiPagePath } from '../wiki/wikiPath';
  import SnippetText from '../wiki/SnippetText.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import FoundItemRow from '../workitem/FoundItemRow.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { itemPath, modalItem, openItem, parseItemPath } from '../workitem/itemModal';
  import { AppConfig, appRoutes } from '../../config';
  import { keyLabels, pageActions, showShortcutHelp, type PageAction } from './shortcuts';
  import { recentItems, type RecentItem } from './recentItems';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemSearchResult } from '../../types/workitem';
  import type { WikiSearchResult } from '../../types/wiki';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    toggleClose: () => void;
  }

  let { xfetch, router, notifications, toggleClose }: Props = $props();

  const LIMIT = 20;
  const listId = $props.id();
  // wiki pages are searched along with work items where there is a wiki
  const withWiki = AppConfig.FeatureWiki;
  const title = $derived(withWiki ? $LL.searchWithWiki() : $LL.itemSearchOpen());

  let query = $state('');
  let results = $state<ItemSearchResult[]>([]);
  let count = $state(0);
  let pages = $state<WikiSearchResult[]>([]);
  let pageCount = $state(0);
  // what the results shown are for, empty before the first answer
  let answered = $state('');
  let active = $state(0);
  let input: any;
  // the person's favorite projects, to go to by name
  let favorites = $state<{ id: string; name: string }[]>([]);
  // all of them, read once something is typed
  let projects = $state<{ id: string; name: string }[]>([]);
  let askedForProjects = false;
  const recent = recentItems($user.id);
  const PROJECT_MATCHES = 10;

  type Command = Pick<PageAction, 'id' | 'label' | 'key' | 'run' | 'within'>;
  type Entry =
    | ({ kind: 'command' } & Command)
    | { kind: 'recent'; item: RecentItem }
    | { kind: 'item'; item: ItemSearchResult }
    | { kind: 'page'; page: WikiSearchResult };

  const term = $derived(query.trim().toLowerCase());
  // favorites are offered from the start, the rest by their names
  const namedProjects = $derived(
    term
      ? projects
          .filter(project => project.name?.toLowerCase().includes(term))
          .filter(project => !favorites.some(favorite => favorite.id === project.id))
          .slice(0, PROJECT_MATCHES)
      : [],
  );
  const goTo = (id: string, label: string, path: string) => ({ id, label, run: () => router.route(path) });
  // offered once typed, leaving room for what was last looked at
  const growthPages = $derived(
    term
      ? [
          goTo('private-feedback', $LL.commandGoPage({ page: $LL.privateFeedback() }), appRoutes.privateFeedback),
          goTo('shoutouts', $LL.commandGoPage({ page: $LL.shoutouts() }), appRoutes.shoutouts),
          goTo('review-results', $LL.commandGoPage({ page: $LL.reviewResultsTitle() }), appRoutes.reviewResults),
          goTo('one-on-ones', $LL.commandGoPage({ page: $LL.oneOnOnes() }), appRoutes.oneOnOnes),
          goTo('goals', $LL.commandGoPage({ page: $LL.goals() }), appRoutes.goals),
          goTo('growth', $LL.commandGoPage({ page: $LL.growth() }), appRoutes.growth),
          goTo('competencies', $LL.commandGoPage({ page: $LL.competencies() }), appRoutes.competencies),
        ]
      : [],
  );
  // what the page offers, with places to go from anywhere
  const commands = $derived<Command[]>(
    [
      ...$pageActions.filter(action => !action.hidden),
      { id: 'my-work', label: $LL.commandGoMyWork(), key: 'g m', run: () => router.route(appRoutes.myWork) },
      { id: 'projects', label: $LL.commandGoProjects(), key: 'g p', run: () => router.route(appRoutes.projects) },
      goTo('my-growth', $LL.commandGoPage({ page: $LL.myGrowth() }), appRoutes.myGrowth),
      ...growthPages,
      ...[...favorites, ...namedProjects].map(project => ({
        id: `project-${project.id}`,
        label: $LL.commandGoProject({ name: project.name }),
        run: () => router.route(`${appRoutes.projects}/${project.id}`),
      })),
      ...($pageActions.some(action => action.key === '?')
        ? []
        : [{ id: 'shortcuts', label: $LL.shortcutHelp(), key: '?', run: () => ($showShortcutHelp = true) }]),
    ].filter(command => command.label.toLowerCase().includes(term)),
  );
  const entries = $derived<Entry[]>([
    ...commands.map(command => ({ kind: 'command' as const, ...command })),
    // until something is searched for, what was last looked at
    ...(term ? [] : recent.map(item => ({ kind: 'recent' as const, item }))),
    ...results.map(item => ({ kind: 'item' as const, item })),
    ...pages.map(page => ({ kind: 'page' as const, page })),
  ]);
  const entryId = (entry: Entry) => {
    if (entry.kind === 'recent') {
      return `${listId}-recent-${entry.item.id}`;
    }
    const id = entry.kind === 'item' ? entry.item.id : entry.kind === 'page' ? entry.page.id : entry.id;

    return `${listId}-${id}`;
  };

  let timer: ReturnType<typeof setTimeout> | undefined;
  // a slower, older search must not replace a newer one
  let request = 0;

  const find = (kind: string, term: string) =>
    xfetch(`/api/users/${$user.id}/${kind}?${new URLSearchParams({ q: term, limit: String(LIMIT) })}`).then(res =>
      res.json(),
    );
  // either search failing leaves what the other found
  const found = (kind: string, term: string) =>
    find(kind, term).catch(() => {
      notifications.danger($LL.itemSearchError());
      return { data: [] };
    });

  function search(term: string) {
    const current = ++request;
    if (!term) {
      results = [];
      pages = [];
      answered = '';
      return;
    }

    Promise.all([found('item-search', term), withWiki ? found('wiki-search', term) : { data: [] }]).then(
      ([items, wiki]) => {
        if (current === request) {
          results = items.data;
          count = items.meta?.count ?? results.length;
          pages = wiki.data;
          pageCount = wiki.meta?.count ?? pages.length;
          answered = term;
          active = 0;
        }
      },
    );
  }

  function handleInput(event: Event) {
    query = (event.target as HTMLInputElement).value;
    active = 0;
    if (query.trim()) {
      loadProjects();
    }
    clearTimeout(timer);
    timer = setTimeout(() => search(query.trim()), 250);
  }

  function open(item: Pick<ItemSearchResult, 'id' | 'projectId'>) {
    toggleClose();
    const ref = { projectId: item.projectId, itemId: item.id };
    // from an item's own page the next one gets a page too
    if (parseItemPath(window.location.pathname) && !modalItem(window.location.search)) {
      router.route(itemPath(ref));
    } else {
      openItem(ref);
    }
  }

  function openPage(page: WikiSearchResult) {
    toggleClose();
    router.route(wikiPagePath(page, page.id));
  }

  function handleKey(event: KeyboardEvent) {
    if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (entries.length) {
        active = (active + (event.key === 'ArrowDown' ? 1 : entries.length - 1)) % entries.length;
        document.getElementById(entryId(entries[active]))?.scrollIntoView({ block: 'nearest' });
      }
    } else if (event.key === 'Enter') {
      event.preventDefault();
      choose(entries[active]);
    }
  }

  function choose(entry: Entry | undefined) {
    if (entry?.kind === 'item' || entry?.kind === 'recent') {
      open(entry.item);
    } else if (entry?.kind === 'page') {
      openPage(entry.page);
    } else if (entry) {
      toggleClose();
      // what acts on the dialog underneath waits until this one has given the focus back to it
      if (entry.within) {
        tick().then(() => setTimeout(entry.run));
      } else {
        entry.run();
      }
    }
  }

  function loadProjects() {
    if (askedForProjects) {
      return;
    }
    askedForProjects = true;
    xfetch(`/api/users/${$user.id}/projects?limit=1000`)
      .then(res => res.json())
      .then(result => {
        projects = result.data ?? [];
      })
      .catch(() => {});
  }

  const noteFor = ({ matchedIn }: ItemSearchResult) => {
    if (matchedIn === 'reference') {
      return $LL.workItemReferenceId();
    }

    return matchedIn === 'comment' ? $LL.itemSearchInComment() : $LL.itemSearchInDescription();
  };

  // not being offered is not worth a message, the search is what the box is for
  function loadFavorites() {
    xfetch(`/api/users/${$user.id}/projects?favorites=true&limit=${LIMIT}`)
      .then(res => res.json())
      .then(result => {
        favorites = result.data ?? [];
      })
      .catch(() => {});
  }

  onMount(() => {
    input?.focus();
    loadFavorites();
  });
  onDestroy(() => clearTimeout(timer));
</script>

<Modal closeModal={toggleClose} ariaLabel={title} widthClasses="md:w-2/3">
  <div class="space-y-3 text-gray-800 dark:text-gray-200">
    <!-- also keeps the dialog's close button clear of the input -->
    <h2 class="pe-8 text-xl font-semibold dark:text-white">{title}</h2>
    <TextInput
      bind:this={input}
      value={query}
      type="search"
      role="combobox"
      aria-label={title}
      aria-expanded={entries.length > 0}
      aria-controls={listId}
      aria-autocomplete="list"
      aria-activedescendant={entries[active] ? entryId(entries[active]) : undefined}
      autocomplete="off"
      maxlength={200}
      placeholder={$LL.itemSearchPlaceholder()}
      oninput={handleInput}
      onkeydown={handleKey}
    />

    <ul id={listId} role="listbox" aria-label={title} class="max-h-96 overflow-y-auto">
      {#each entries as entry, index (entryId(entry))}
        <!-- the keyboard works through the input above, which keeps the focus -->
        <li
          id={entryId(entry)}
          role="option"
          aria-selected={index === active}
          class="rounded-lg px-3 py-2 {index === active ? 'bg-indigo-50 dark:bg-indigo-900/40' : ''}"
          onmousemove={() => (active = index)}
        >
          {#if entry.kind === 'recent'}
            <button
              type="button"
              tabindex="-1"
              class="flex w-full items-center justify-between gap-4 text-start"
              data-testid="recent-item"
              onclick={() => choose(entry)}
            >
              <span class="min-w-0 break-words">
                <span class="me-1 font-mono text-sm" dir="ltr">{entry.item.itemKey}</span>
                {entry.item.title}
              </span>
              <span class="shrink-0 text-sm text-gray-500 dark:text-gray-400">{$LL.shortcutRecent()}</span>
            </button>
          {:else if entry.kind === 'item'}
            <FoundItemRow
              item={entry.item}
              note={noteFor(entry.item)}
              snippet={entry.item.snippet}
              onOpen={toggleClose}
            />
          {:else if entry.kind === 'page'}
            <button
              type="button"
              tabindex="-1"
              class="flex w-full items-start gap-3 text-start"
              data-testid="search-wiki-page"
              onclick={() => choose(entry)}
            >
              <BookOpen class="mt-1 h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
              <span class="min-w-0 break-words">
                <span class="font-semibold">{entry.page.title}</span>
                <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{entry.page.ownerName}</span>
                {#if entry.page.snippet}
                  <SnippetText
                    class="block text-sm text-gray-600 dark:text-gray-400"
                    text={entry.page.snippet}
                  />
                {/if}
              </span>
            </button>
          {:else}
            <button
              type="button"
              tabindex="-1"
              class="flex w-full items-center justify-between gap-4 text-start"
              data-testid="command-{entry.id}"
              onclick={() => choose(entry)}
            >
              <span>{entry.label}</span>
              {#if entry.key}
                <kbd
                  class="rounded border border-gray-300 bg-gray-100 px-2 py-0.5 font-mono text-sm dark:border-gray-600 dark:bg-gray-700"
                  dir="ltr">{keyLabels(entry.key).join(' ')}</kbd
                >
              {/if}
            </button>
          {/if}
        </li>
      {/each}
    </ul>

    {#if answered && results.length === 0 && pages.length === 0}
      <p role="status">{withWiki ? $LL.searchWithWikiNone() : $LL.itemSearchNone()}</p>
    {:else if count > results.length || pageCount > pages.length}
      <p class="text-sm text-gray-500 dark:text-gray-400" role="status">
        {$LL.itemSearchMore({ shown: results.length + pages.length, count: count + pageCount })}
      </p>
    {/if}
  </div>
</Modal>
