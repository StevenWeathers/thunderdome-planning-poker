<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import WikiItemTable from './WikiItemTable.svelte';
  import { EMBED_COLUMNS, embedLookupName, formatEmbed, parseEmbed, type EmbedColumn } from './workItemEmbeds';
  import LL from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { WikiEmbedOptions } from '../../types/wiki';

  // Builds, or changes, a table of work items for a page from choices rather than from its text. What it offers is
  // what the person can open, and the table shown under the choices is the one the page will have.
  interface Props {
    apiPrefix: string;
    xfetch: (path: string, options?: any) => Promise<any>;
    /** the text of the table being changed, none for a new one */
    existing: string | null;
    onApply: (text: string) => void;
    onClose: () => void;
  }

  let { apiPrefix, xfetch, existing, onApply, onClose }: Props = $props();

  const start = untrack(() => parseEmbed(existing ?? ''));
  let project = $state(start?.query.project ?? '');
  let status = $state(start?.query.status ?? '');
  let type = $state(start?.query.type ?? '');
  let sprint = $state(start?.query.sprint ?? '');
  let release = $state(start?.query.release ?? '');
  let assignee = $state(start?.query.assignee ?? '');
  let label = $state(start?.query.label ?? '');
  // kept as it was, as there is no choice for it
  const limit = start?.query.limit ?? '';
  let columns = $state<EmbedColumn[]>(start?.columns ?? ['key', 'title', 'status', 'assignee']);

  let options = $state.raw<WikiEmbedOptions | null>(null);
  let failed = $state(false);

  function load(key: string) {
    failed = false;
    xfetch(`${apiPrefix}/wiki/items/options${key ? `?project=${encodeURIComponent(key)}` : ''}`)
      .then((response: Response) => response.json())
      .then((result: { data: WikiEmbedOptions }) => (options = result.data))
      .catch(() => (failed = true));
  }

  onMount(() => load(project));

  function chooseProject(key: string) {
    project = key;
    status = type = sprint = release = assignee = label = '';
    load(key);
  }

  // a value written by hand that the project doesn't offer is kept as a choice rather than lost
  const withCurrent = (names: string[] | undefined, current: string) =>
    current && !(names ?? []).some(name => name.toLowerCase() === current.toLowerCase())
      ? [...(names ?? []), current]
      : (names ?? []);

  const withCurrentLookup = (found: WikiEmbedOptions['statuses'] | undefined, current: string) =>
    current && !(found ?? []).some(entry => entry.name.toLowerCase() === current.toLowerCase())
      ? [...(found ?? []), { name: current, key: '', isGlobal: false }]
      : (found ?? []);

  const headings = $derived<Record<EmbedColumn, string>>({
    key: $LL.wikiItemsKey(),
    title: $LL.workItemTitle(),
    status: $LL.workItemStatus(),
    type: $LL.workItemType(),
    priority: $LL.workItemPriority(),
    assignee: $LL.assignees(),
    sprint: $PL.workItemSprint(),
    release: $LL.workItemRelease(),
  });

  const table = $derived({
    query: Object.fromEntries(
      Object.entries({ project, status, type, sprint, release, assignee, label, limit }).filter(([, value]) => value),
    ) as Record<string, string>,
    // in the order the table has them, whichever was ticked first
    columns: EMBED_COLUMNS.filter(column => columns.includes(column)),
  });

  const field =
    'w-full rounded border-2 border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100';
  const canApply = $derived(!!project && table.columns.length > 0);

  function toggle(column: EmbedColumn, on: boolean) {
    columns = on ? [...columns, column] : columns.filter(other => other !== column);
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiItemsTitle()} widthClasses="md:w-2/3">
  <div class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="wiki-items-dialog">
    <h2 class="text-xl font-semibold">{$LL.wikiItemsTitle()}</h2>

    {#if failed}
      <p class="text-red-600 dark:text-red-400" role="alert">{$LL.wikiItemsOptionsError()}</p>
    {/if}

    <div class="grid gap-3 md:grid-cols-2">
      <label class="block md:col-span-2">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.project()}</span>
        <select
          class={field}
          value={project}
          onchange={event => chooseProject(event.currentTarget.value)}
          data-testid="wiki-items-project"
        >
          <option value="">{$LL.wikiItemsChooseProject()}</option>
          {#each options?.projects ?? [] as found (found.key)}
            <option value={found.key}>{found.name} ({found.key})</option>
          {/each}
          {#if project && !options?.projects.some(found => found.key.toLowerCase() === project.toLowerCase())}
            <option value={project}>{project}</option>
          {/if}
        </select>
      </label>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.workItemStatus()}</span>
        <select class={field} bind:value={status} disabled={!project} data-testid="wiki-items-status">
          <option value="">{$LL.wikiItemsAny()}</option>
          <option value="open">{$LL.wikiItemsNotDone()}</option>
          <option value="done">{$LL.wikiItemsDone()}</option>
          {#each withCurrentLookup(options?.statuses, ['open', 'done'].includes(status) ? '' : status) as found (found.name)}
            <option value={found.name}>{embedLookupName(found, 'statuses', $LL)}</option>
          {/each}
        </select>
      </label>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.workItemType()}</span>
        <select class={field} bind:value={type} disabled={!project} data-testid="wiki-items-type">
          <option value="">{$LL.wikiItemsAny()}</option>
          {#each withCurrentLookup(options?.types, type) as found (found.name)}
            <option value={found.name}>{embedLookupName(found, 'types', $LL)}</option>
          {/each}
        </select>
      </label>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$PL.workItemSprint()}</span>
        <select class={field} bind:value={sprint} disabled={!project} data-testid="wiki-items-sprint">
          <option value="">{$LL.wikiItemsAny()}</option>
          <option value="current">{$PL.wikiItemsCurrentSprint()}</option>
          {#each withCurrent(options?.sprints, sprint.toLowerCase() === 'current' ? '' : sprint) as name (name)}
            <option value={name}>{name}</option>
          {/each}
        </select>
      </label>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.workItemRelease()}</span>
        <select class={field} bind:value={release} disabled={!project} data-testid="wiki-items-release">
          <option value="">{$LL.wikiItemsAny()}</option>
          {#each withCurrent(options?.releases, release) as name (name)}
            <option value={name}>{name}</option>
          {/each}
        </select>
      </label>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.assignees()}</span>
        <select class={field} bind:value={assignee} disabled={!project} data-testid="wiki-items-assignee">
          <option value="">{$LL.wikiItemsAny()}</option>
          <option value="me">{$LL.wikiItemsMe()}</option>
          {#each withCurrent(options?.assignees, assignee.toLowerCase() === 'me' ? '' : assignee) as name (name)}
            <option value={name}>{name}</option>
          {/each}
        </select>
      </label>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.workItemLabels()}</span>
        <select class={field} bind:value={label} disabled={!project} data-testid="wiki-items-label">
          <option value="">{$LL.wikiItemsAny()}</option>
          {#each withCurrent(options?.labels, label) as name (name)}
            <option value={name}>{name}</option>
          {/each}
        </select>
      </label>
    </div>

    <fieldset>
      <legend class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiItemsColumns()}</legend>
      <div class="flex flex-wrap gap-x-4 gap-y-1">
        {#each EMBED_COLUMNS as column (column)}
          <label class="flex cursor-pointer items-center gap-1">
            <input
              type="checkbox"
              checked={columns.includes(column)}
              onchange={event => toggle(column, event.currentTarget.checked)}
              data-testid="wiki-items-column-{column}"
            />
            {headings[column]}
          </label>
        {/each}
      </div>
    </fieldset>

    {#if project}
      <section aria-label={$LL.wikiItemsPreview()}>
        <h3 class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiItemsPreview()}</h3>
        <div class="max-h-64 overflow-auto rounded border border-gray-300 p-2 dark:border-gray-600">
          {#key JSON.stringify(table)}
            <WikiItemTable {table} {apiPrefix} {xfetch} />
          {/key}
        </div>
      </section>
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton onClick={() => onApply(formatEmbed(table))} disabled={!canApply} testid="wiki-items-apply">
        {existing ? $LL.update() : $LL.wikiItemsInsert()}
      </SolidButton>
    </div>
  </div>
</Modal>
