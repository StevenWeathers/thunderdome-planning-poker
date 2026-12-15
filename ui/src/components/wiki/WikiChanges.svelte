<script lang="ts">
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiChange } from '../../types/wiki';

  interface Props {
    /** the API of the recent changes, such as .../wiki/changes */
    changesPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    canSeeTrash: boolean;
    /** whether this is shown when the wiki is opened with no page */
    landing: boolean;
    onLanding: (landing: boolean) => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { changesPath, basePath, canSeeTrash, landing, onLanding, xfetch, notifications }: Props = $props();

  const PAGE_SIZE = 20;

  let changes = $state<WikiChange[] | null>(null);
  let count = $state(0);
  let authors = $state<{ id: string; name: string }[]>([]);
  let author = $state('');
  let from = $state('');
  let to = $state('');
  // how many the server has given, which can be more than are shown when pages change while paging
  let offset = 0;
  let asked = 0;

  const filtered = $derived(Boolean(author || from || to));

  // the start of a day where the reader is, some days after it
  function startOf(date: string, daysLater = 0) {
    const day = new Date(`${date}T00:00:00`);
    day.setDate(day.getDate() + daysLater);
    return day.toISOString();
  }

  function load(more = false) {
    const request = ++asked;
    const query = new URLSearchParams({ limit: `${PAGE_SIZE}`, offset: `${more ? offset : 0}` });
    if (author) {
      query.set('userId', author);
    }
    if (from) {
      query.set('from', startOf(from));
    }
    if (to) {
      query.set('to', startOf(to, 1));
    }
    if (!more) {
      changes = null;
    }
    xfetch(`${changesPath}?${query}`)
      .then(res => res.json())
      .then(result => {
        // the filters may have changed since
        if (request !== asked) {
          return;
        }
        const found: WikiChange[] = result.data;
        const shown = more ? (changes ?? []) : [];
        offset = (more ? offset : 0) + found.length;
        changes = [...shown, ...found.filter(next => !shown.some(change => change.id === next.id))];
        count = found.length ? result.meta.count : changes.length;
      })
      .catch(() => notifications.danger($LL.wikiLoadError()));
  }

  function clear() {
    author = from = to = '';
    load();
  }

  onMount(() => {
    load();
    xfetch(`${changesPath}/authors`)
      .then(res => res.json())
      .then(result => (authors = result.data))
      // the changes are still listed, only not narrowed by person
      .catch(() => {});
  });

  const kinds = $derived({
    created: $LL.wikiChangeCreated(),
    edited: $LL.wikiChangeEdited(),
    moved: $LL.wikiChangeMoved(),
    restored: $LL.wikiChangeRestored(),
    deleted: $LL.wikiChangeDeleted(),
  });

  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const labelClass = 'mb-1 block text-sm font-semibold';
  // as tall as the person's dropdown beside them, and outlined as it is
  const dateClass =
    '!h-[38px] !rounded !border !border-gray-300 !bg-white !py-0 !text-base dark:!border-gray-700 dark:!bg-gray-900';
</script>

<section data-testid="wiki-changes" aria-label={$LL.wikiChanges()}>
  <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
    <h2 class="text-2xl font-semibold dark:text-white">{$LL.wikiChanges()}</h2>
    <Checkbox
      id="wikiChangesLanding"
      label={$LL.wikiChangesLanding()}
      bind:checked={() => landing, checked => onLanding(Boolean(checked))}
    />
  </div>

  <div class="mb-4 flex flex-wrap items-end gap-3">
    <div class="min-w-48">
      <label class={labelClass} for="wikiChangesAuthor">{$LL.wikiChangesPerson()}</label>
      <SelectInput id="wikiChangesAuthor" bind:value={author} onchange={() => load()}>
        <option value="">{$LL.wikiChangesAnyone()}</option>
        {#each authors as person (person.id)}
          <option value={person.id}>{person.name}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="wikiChangesFrom">{$LL.wikiChangesFrom()}</label>
      <TextInput
        id="wikiChangesFrom"
        type="date"
        bind:value={from}
        max={to || undefined}
        onchange={() => load()}
        class={dateClass}
      />
    </div>
    <div>
      <label class={labelClass} for="wikiChangesTo">{$LL.wikiChangesTo()}</label>
      <TextInput
        id="wikiChangesTo"
        type="date"
        bind:value={to}
        min={from || undefined}
        onchange={() => load()}
        class={dateClass}
      />
    </div>
    {#if filtered}
      <HollowButton onClick={clear} testid="wiki-changes-clear">{$LL.clear()}</HollowButton>
    {/if}
  </div>

  {#if changes && !changes.length}
    <p class="text-gray-500 dark:text-gray-400">{filtered ? $LL.wikiChangesNone() : $LL.wikiChangesEmpty()}</p>
  {/if}
  <ul class="divide-y divide-gray-300 dark:divide-gray-700">
    {#each changes ?? [] as change (change.id)}
      <li class="flex flex-wrap items-center justify-between gap-2 py-2" data-testid="wiki-change">
        <div class="min-w-0">
          <div class="break-words font-semibold">
            {#if change.icon}<span class="me-1" aria-hidden="true">{change.icon}</span>{/if}
            {#if change.kind === 'deleted'}
              <span class="text-gray-600 line-through dark:text-gray-400">{change.title}</span>
            {:else}
              <a class={linkClass} href="{basePath}/{change.id}">{change.title}</a>
            {/if}
          </div>
          <div class="text-sm text-gray-500 dark:text-gray-400">
            <span class="me-1 rounded bg-gray-200 px-1.5 font-semibold text-gray-700 dark:bg-gray-700 dark:text-gray-200">
              {kinds[change.kind]}
            </span>
            {change.userName || '?'} · {new Date(change.changedAt).toLocaleString()}
          </div>
        </div>
        {#if change.kind === 'edited'}
          <a
            class="text-sm {linkClass}"
            href="{basePath}/{change.id}?history"
            aria-label={$LL.wikiChangesDiffOf({ title: change.title })}
          >
            {$LL.wikiChangesDiff()}
          </a>
        {:else if change.kind === 'deleted' && canSeeTrash}
          <a class="text-sm {linkClass}" href="{basePath}/trash">{$LL.wikiTrash()}</a>
        {/if}
      </li>
    {/each}
  </ul>
  {#if changes && changes.length < count}
    <button type="button" class="mt-2 px-2 py-1 {linkClass}" onclick={() => load(true)}>
      {$LL.wikiChangesMore()}
    </button>
  {/if}
</section>
