<script lang="ts">
  import { onMount } from 'svelte';
  import RichText from '../workitem/RichText.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { diffLines, textLines } from './wikiDiff';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiPage, WikiPageVersion, WikiPageVersionSummary } from '../../types/wiki';

  interface Props {
    /** the API of the page, such as .../wiki/pages/{id} */
    pagePath: string;
    /** the page as it is now */
    current: WikiPage;
    canRestore: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    onRestore: (version: WikiPageVersion) => void;
    onClose: () => void;
  }

  let { pagePath, current, canRestore, xfetch, notifications, onRestore, onClose }: Props = $props();

  const PAGE_SIZE = 20;

  type View = 'page' | 'save' | 'now';

  let versions = $state<WikiPageVersionSummary[]>([]);
  let more = $state(false);
  let chosen = $state<number | null>(null);
  let version = $state<WikiPageVersion | null>(null);
  // the one before it, which is nothing for the first
  let previous = $state<{ title: string; bodyHtml: string } | null>(null);
  let view = $state<View>('save');

  const data = (path: string) => xfetch(path).then(res => res.json().then((result: any) => result.data));
  const failed = () => notifications.danger($LL.wikiLoadError());

  function loadVersions() {
    data(`${pagePath}/versions?limit=${PAGE_SIZE}&offset=${versions.length}`)
      .then((found: WikiPageVersionSummary[]) => {
        versions = [...versions, ...found];
        more = found.length === PAGE_SIZE;
        if (chosen === null && versions.length) {
          choose(versions[0].version);
        }
      })
      .catch(failed);
  }

  function choose(number: number) {
    chosen = number;
    Promise.all([
      data(`${pagePath}/versions/${number}`),
      number > 1 ? data(`${pagePath}/versions/${number - 1}`) : { title: '', bodyHtml: '' },
    ])
      .then(([found, before]) => {
        // another may have been chosen since
        if (number === chosen) {
          version = found;
          previous = before;
        }
      })
      .catch(failed);
  }

  onMount(loadVersions);

  type Side = { title: string; bodyHtml: string };

  const compared = $derived.by(() => {
    if (!version || !previous || view === 'page') {
      return null;
    }
    const [before, after]: Side[] = view === 'save' ? [previous, version] : [version, current];
    const lines = diffLines(
      [before.title, ...textLines(before.bodyHtml)].filter(Boolean),
      [after.title, ...textLines(after.bodyHtml)].filter(Boolean),
    );
    const changed = lines.some(line => line.type !== 'same');

    return { lines, changed, formatting: !changed && before.bodyHtml !== after.bodyHtml };
  });

  const views = $derived<{ id: View; label: string }[]>([
    { id: 'save', label: $LL.wikiViewChanges() },
    { id: 'now', label: $LL.wikiViewCompare() },
    { id: 'page', label: $LL.wikiViewPage() },
  ]);

  const chosenClass = 'bg-indigo-100 font-semibold dark:bg-indigo-900';
  const plainClass = 'hover:bg-gray-200 dark:hover:bg-gray-700';
</script>

<section data-testid="wiki-history" aria-label={$LL.wikiHistory()}>
  <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
    <h2 class="min-w-0 break-words text-2xl font-semibold dark:text-white">{$LL.wikiHistory()}: {current.title}</h2>
    <HollowButton onClick={onClose} testid="wiki-history-close">{$LL.wikiHistoryClose()}</HollowButton>
  </div>

  <ul class="mb-4 max-h-60 overflow-y-auto rounded-lg border border-gray-300 p-1 dark:border-gray-600">
    {#each versions as entry (entry.version)}
      <li>
        <button
          type="button"
          class="flex w-full flex-wrap gap-x-3 rounded px-2 py-1 text-start {entry.version === chosen
            ? chosenClass
            : plainClass}"
          aria-pressed={entry.version === chosen}
          data-testid="wiki-version"
          onclick={() => choose(entry.version)}
        >
          <span>{$LL.wikiVersionNumber({ number: entry.version })}</span>
          <span class="text-gray-600 dark:text-gray-400">
            {entry.createdByName || '?'} · {new Date(entry.createdAt).toLocaleString()}
          </span>
          {#if entry.version === current.version}
            <span class="font-semibold">{$LL.wikiVersionCurrent()}</span>
          {/if}
        </button>
      </li>
    {/each}
    {#if more}
      <li>
        <button type="button" class="px-2 py-1 text-blue-600 dark:text-sky-400" onclick={loadVersions}>
          {$LL.wikiLoadMore()}
        </button>
      </li>
    {/if}
  </ul>

  {#if version}
    <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap gap-1 rounded-lg border border-gray-300 p-1 dark:border-gray-600">
        {#each views as entry (entry.id)}
          <button
            type="button"
            class="rounded px-3 py-1 text-sm {view === entry.id ? chosenClass : plainClass}"
            aria-pressed={view === entry.id}
            onclick={() => (view = entry.id)}
          >
            {entry.label}
          </button>
        {/each}
      </div>
      {#if canRestore && version.version !== current.version}
        <SolidButton onClick={() => onRestore(version!)} testid="wiki-restore-version">
          {$LL.wikiRestoreVersion()}
        </SolidButton>
      {/if}
    </div>

    <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
      {#if !compared}
        <h3 class="mb-2 break-words text-xl font-semibold">{version.title}</h3>
        <RichText html={version.bodyHtml} testid="wiki-version-body" />
      {:else if !compared.changed}
        <p class="text-gray-600 dark:text-gray-400">
          {compared.formatting ? $LL.wikiFormattingOnly() : $LL.wikiNoChanges()}
        </p>
      {:else}
        <div data-testid="wiki-diff">
          {#each compared.lines as line, i (i)}
            {#if line.type === 'added'}
              <ins class="block break-words bg-green-100 px-2 no-underline dark:bg-green-900">
                <span class="sr-only">{$LL.wikiAdded()}</span><span aria-hidden="true">+ </span>{line.text}
              </ins>
            {:else if line.type === 'removed'}
              <del class="block break-words bg-red-100 px-2 dark:bg-red-900">
                <span class="sr-only">{$LL.wikiRemoved()}</span><span aria-hidden="true">− </span>{line.text}
              </del>
            {:else}
              <p class="break-words px-2 text-gray-600 dark:text-gray-400">{line.text}</p>
            {/if}
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</section>
