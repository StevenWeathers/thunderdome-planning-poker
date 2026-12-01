<script lang="ts">
  import { flushSync, tick } from 'svelte';
  import { Printer } from '@lucide/svelte';
  import RichText from './RichText.svelte';
  import { itemLookupName } from './itemLookups';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemLookupKind, ItemLookups, WorkItem } from '../../types/workitem';

  interface Props {
    item: WorkItem;
    childItems: WorkItem[];
    lookups: ItemLookups;
    projectName: string;
  }

  let { item, childItems, lookups, projectName }: Props = $props();

  // the copy only exists while printing, so that the page doesn't hold everything twice
  let printing = $state(false);
  let copy = $state<HTMLElement>();
  let pageTitle: string | null = null;

  const lookupName = (kind: ItemLookupKind, id: string | null) => {
    const entry = lookups[kind].find(other => other.id === id);
    return entry ? itemLookupName(entry, kind, $LL) : '';
  };
  const formatDate = (date: string) => new Date(date).toLocaleDateString(undefined, { timeZone: 'UTC' });
  const formatTime = (time: string) => new Date(time).toLocaleString();

  const fields = $derived(
    [
      [$LL.workItemStatus(), lookupName('statuses', item.statusId)],
      [$LL.workItemType(), lookupName('types', item.typeId)],
      [$LL.workItemPriority(), lookupName('priorities', item.priorityId)],
      [$LL.workItemAssignees(), item.assignees.map(person => person.name).join(', ')],
      [$LL.workItemReporter(), item.reporter?.name],
      [$LL.workItemParent(), item.parentKey],
      [$LL.workItemRelease(), item.releaseName],
      [$LL.workItemSprint(), item.sprintName],
      [$LL.workItemStoryPoints(), item.storyPoints],
      [$LL.workItemLabels(), item.labels?.join(', ')],
      [$LL.workItemStartDate(), item.startDate && formatDate(item.startDate)],
      [$LL.workItemEndDate(), item.endDate && formatDate(item.endDate)],
      [$LL.workItemReferenceId(), item.externalReferenceId],
      [$LL.workItemReferenceLink(), item.externalReferenceLink],
    ].filter(([, value]) => value),
  );

  function prepare() {
    if (pageTitle === null) {
      pageTitle = document.title;
      // browsers name the saved PDF after the page's title
      document.title = `${item.itemKey} ${item.title}`;
    }
    printing = true;
  }

  function finish() {
    printing = false;
    if (pageTitle !== null) {
      document.title = pageTitle;
      pageTitle = null;
    }
  }

  async function print() {
    prepare();
    await tick();
    // a picture that hasn't arrived would print as a gap, one that fails shouldn't stop the printing
    await Promise.all([...(copy?.querySelectorAll('img') ?? [])].map(image => image.decode().catch(() => {})));
    window.print();
  }

  // the browser's own print command doesn't wait, so the copy must be there at once
  function handleBeforePrint() {
    flushSync(prepare);
  }

  // moved out of the app, so that everything else can be left off the paper
  function toBody(node: HTMLElement) {
    document.body.appendChild(node);

    return { destroy: () => node.remove() };
  }
</script>

<svelte:window onbeforeprint={handleBeforePrint} onafterprint={finish} />

<button
  type="button"
  class="rounded-lg p-1.5 text-gray-500 hover:bg-gray-200 hover:text-gray-900 dark:text-gray-400 dark:hover:bg-gray-600 dark:hover:text-white"
  aria-label={$LL.exportPdf()}
  title={$LL.exportPdf()}
  data-testid="item-print"
  onclick={print}
>
  <Printer class="h-5 w-5" aria-hidden="true" />
</button>

{#if printing}
  <div>
    <article class="item-print break-words" bind:this={copy} use:toBody data-testid="item-print-copy">
      <p class="text-sm">{projectName}</p>
      <h1 class="mb-4 text-3xl font-semibold font-rajdhani">
        <span dir="ltr">{item.itemKey}</span>
        {item.title}
      </h1>
      {#if item.archivedAt}
        <p class="mb-4">{$LL.workItemArchivedNotice()}</p>
      {/if}
      <dl class="mb-4 grid grid-cols-[max-content_minmax(0,1fr)] gap-x-4 gap-y-1">
        {#each fields as [label, value] (label)}
          <dt class="font-semibold">{label}</dt>
          <dd>{value}</dd>
        {/each}
      </dl>
      {#if item.description}
        <h2 class="mb-1 text-xl font-semibold break-after-avoid">{$LL.description()}</h2>
        <RichText html={item.description} class="mb-4" />
      {/if}
      {#if childItems.length}
        <h2 class="mb-1 text-xl font-semibold break-after-avoid">{$LL.workItemChildren()}</h2>
        <ul class="mb-4">
          {#each childItems as child (child.id)}
            <li class="break-inside-avoid">
              <span dir="ltr">{child.itemKey}</span>
              {child.title} ({lookupName('statuses', child.statusId)})
            </li>
          {/each}
        </ul>
      {/if}
      <p class="text-sm">{$LL.workItemCreatedAt({ time: formatTime(item.createdAt) })}</p>
      <p class="text-sm">{$LL.workItemUpdatedAt({ time: formatTime(item.updatedAt) })}</p>
    </article>
  </div>
{/if}

<style>
  :global(.item-print) {
    display: none;
  }

  @media print {
    /* :has scopes these rules to while there is a copy to print */
    :global(html:has(.item-print)),
    :global(body:has(> .item-print)) {
      display: block !important;
      height: auto !important;
      min-height: 0 !important;
      overflow: visible !important;
      background: #fff !important;
    }

    :global(body:has(> .item-print) > :not(.item-print)) {
      display: none !important;
    }

    :global(body > .item-print) {
      display: block;
    }

    /* an item open in a dialog over another's page is the one being read, and its copy comes last */
    :global(body > .item-print:has(~ .item-print)) {
      display: none;
    }

    /* dark mode would otherwise print light text on white paper */
    :global(.item-print),
    :global(.item-print *) {
      color: #000 !important;
    }
  }
</style>
