<script lang="ts">
  import { BookOpen, Copy, Download, FileUp, Printer, Square, SquareCheck } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import PublishPage from './PublishPage.svelte';
  import PublishWikiPage from './PublishWikiPage.svelte';
  import { AppConfig } from '../../config';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import ActionItemMeta from './ActionItemMeta.svelte';
  import RotiSummary from './RotiSummary.svelte';
  import { exportGroups, exportItem, exportComments, reactionCounts } from './retroExportModel';
  import { retroExportFilename, retroToMarkdown, type ExportableRetro } from './retroMarkdown';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    retro: ExportableRetro;
    notifications: NotificationService;
    /** with these, a facilitator can publish the results to a wiki such as Confluence */
    retroId?: string;
    xfetch?: ApiClient;
    isFacilitator?: boolean;
    /** of a team's retro, whose wiki the results can be added to */
    teamId?: string;
  }

  let { retro, notifications, retroId, xfetch, isFacilitator = false, teamId }: Props = $props();

  let publishing = $state(false);
  const canPublish = $derived(
    isFacilitator && Boolean(retroId && xfetch) && $user.rank !== 'GUEST' &&
      (!AppConfig.SubscriptionsEnabled || Boolean($user.subscribed)),
  );

  let publishingWiki = $state(false);
  const canPublishWiki = $derived(
    Boolean(AppConfig.FeatureWiki && teamId && isFacilitator && retroId && xfetch) && $user.rank !== 'GUEST',
  );

  const markdown = () => retroToMarkdown(retro, $LL.actionItems(), {
      dueDate: $LL.retroActionDueDate(),
      fromGroup: $LL.retroActionFromGroup(),
      rotiTitle: $LL.retroRotiHeading(),
      groupsTitle: $LL.retroExportGroups(),
      votes: (count: number) => $LL.retroExportVotes({ count }),
      cards: (count: number) => $LL.retroGroupCardCount({ count }),
      reactionsLabel: $LL.retroExportReactions(),
      commentsLabel: $LL.comments(),
      rotiSummary: (average: string, count: number) => $LL.retroRotiSummary({ average, count }),
    });

  function downloadMarkdown() {
    const url = URL.createObjectURL(new Blob([markdown()], { type: 'text/markdown;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = retroExportFilename(retro.name, 'md');
    link.click();
    URL.revokeObjectURL(url);
  }

  async function copyMarkdown() {
    try {
      // clipboard is unavailable on insecure (http) origins
      await navigator.clipboard.writeText(markdown());
      notifications.success($LL.exportMarkdownCopied());
    } catch (error) {
      console.error(error);
      notifications.danger($LL.exportMarkdownCopyError());
    }
  }

  // the browser's "Save as PDF" keeps every alphabet and right-to-left text intact without a PDF library
  const exportPdf = () => window.print();

  const groups = $derived(exportGroups(retro));
</script>

<div class="flex flex-col flex-grow w-full p-4 dark:text-white" data-retro-export>
  <div class="flex flex-wrap gap-2 px-4 mb-6 print:hidden">
    <SolidButton color="blue" onClick={downloadMarkdown} testid="retro-export-markdown">
      <Download class="w-4 h-4 me-2" aria-hidden="true" />
      {$LL.exportDownloadMarkdown()}
    </SolidButton>
    <SolidButton color="blue" onClick={copyMarkdown} testid="retro-export-copy-markdown">
      <Copy class="w-4 h-4 me-2" aria-hidden="true" />
      {$LL.exportCopyMarkdown()}
    </SolidButton>
    <SolidButton color="blue" onClick={exportPdf} testid="retro-export-pdf">
      <Printer class="w-4 h-4 me-2" aria-hidden="true" />
      {$LL.exportPdf()}
    </SolidButton>
    {#if canPublishWiki}
      <SolidButton color="blue" onClick={() => (publishingWiki = true)} testid="retro-export-wiki">
        <BookOpen class="w-4 h-4 me-2" aria-hidden="true" />
        {$LL.retroPublishWiki()}
      </SolidButton>
    {/if}
    {#if canPublish}
      <SolidButton color="blue" onClick={() => (publishing = true)} testid="retro-export-confluence">
        <FileUp class="w-4 h-4 me-2" aria-hidden="true" />
        {$LL.retroPublishConfluence()}
      </SolidButton>
    {/if}
  </div>
  <div class="px-4 break-words">
    <h1 class="hidden print:block text-4xl font-rajdhani mb-4">{retro.name}</h1>
    {#each retro.template.format.columns as column (column.name)}
      <div class="mb-4">
        <h2 class="text-3xl font-rajdhani break-after-avoid">{column.label}</h2>
        <ul class="ps-12 text-lg">
          {#each retro.items as item (item.id)}
            {#if item.type === column.name}
              <li class="break-inside-avoid">
                &bull; {item.content}
                {#each item.tags ?? [] as tag}
                  <span class="ms-1 text-sm text-gray-600 dark:text-gray-400">[{tag}]</span>
                {/each}
                {#if exportItem(retro, item).author}
                  <span class="text-sm text-gray-600 dark:text-gray-400">&mdash; {exportItem(retro, item).author}</span>
                {/if}
                {@render details(reactionCounts(item.reactions), exportComments(retro, item.comments))}
              </li>
            {/if}
          {/each}
        </ul>
      </div>
    {/each}
    {#if groups.length > 0}
      <div class="mb-4" data-testid="retro-export-groups">
        <h2 class="text-3xl font-rajdhani break-after-avoid">{$LL.retroExportGroups()}</h2>
        {#each groups as group (group.id)}
          <div class="ps-6 mb-3 break-inside-avoid">
            <h3 class="text-xl font-semibold">
              {group.title}
              <span class="text-base font-normal text-gray-600 dark:text-gray-400">
                &mdash; {$LL.retroExportVotes({ count: group.votes })}, {$LL.retroGroupCardCount({ count: group.items.length })}
              </span>
            </h3>
            <ul class="ps-6 text-lg">
              {#each group.items as item (item.id)}
                <li>&bull; {item.content}</li>
              {/each}
            </ul>
          </div>
        {/each}
      </div>
    {/if}
    <div class="mb-4">
      <h2 class="text-3xl font-rajdhani break-after-avoid">{$LL.actionItems()}</h2>
      <ul class="ps-12 text-lg">
        {#each retro.actionItems as item (item.id)}
          <li class="break-inside-avoid">
            {#if item.completed}
              <SquareCheck class="inline w-4 h-4 me-1" role="img" aria-label={$LL.completed()} />
            {:else}
              <Square class="inline w-4 h-4 me-1" aria-hidden="true" />
            {/if}
            <span class="whitespace-pre-wrap">{item.content}</span>
            {#if item.assignees?.length}
              <span class="text-gray-600 dark:text-gray-400">
                &mdash; {item.assignees.map(a => a.name).join(', ')}
              </span>
            {/if}
            <ActionItemMeta action={item} />
            {@render details([], exportComments(retro, item.comments))}
          </li>
        {/each}
      </ul>
    </div>
    {#if retro.roti}
      <div class="hidden print:block mb-4 max-w-xl break-inside-avoid">
        <h2 class="text-3xl font-rajdhani break-after-avoid">{$LL.retroRotiHeading()}</h2>
        <div class="ps-12 text-lg">
          <RotiSummary counts={retro.roti.counts} />
        </div>
      </div>
    {/if}
  </div>
</div>

{#snippet details(reactions: ReturnType<typeof reactionCounts>, comments: ReturnType<typeof exportComments>)}
  {#if reactions.length}
    <div class="ps-6 text-sm text-gray-600 dark:text-gray-400" data-testid="retro-export-reactions">
      {$LL.retroExportReactions()}: {reactions.map(r => `${r.reaction} ${r.count}`).join(', ')}
    </div>
  {/if}
  {#each comments as comment}
    <div class="ps-6 text-sm text-gray-600 dark:text-gray-400" data-testid="retro-export-comment">
      {$LL.comments()} &mdash; {comment.author ? `${comment.author}: ` : ""}{comment.text}
    </div>
  {/each}
{/snippet}

{#if publishingWiki && retroId && xfetch}
  <PublishWikiPage
    path={`/api/retros/${retroId}`}
    name={retro.name}
    labels={() => ({ actionItemsLabel: $LL.actionItems(), linksLabel: $LL.sessionLinks() })}
    notice={$LL.retroPublishWikiNotice()}
    {xfetch}
    {notifications}
    closeModal={() => (publishingWiki = false)}
  />
{/if}

{#if publishing && retroId && xfetch}
  <PublishPage
    path={`/api/retros/${retroId}`}
    name={retro.name}
    labels={() => ({ actionItemsLabel: $LL.actionItems() })}
    notice={$LL.retroPublishNotice()}
    {xfetch}
    {notifications}
    closeModal={() => (publishing = false)}
  />
{/if}

<style>
  /* print only the retro results; :has scopes these rules to while the export view is open */
  @media print {
    :global(body:has([data-retro-export]) :is(header, footer, .toasts)) {
      display: none !important;
    }

    /* flex layouts don't paginate reliably */
    :global(body:has([data-retro-export])),
    :global(body:has([data-retro-export]) :is(main, main > div, [data-retro-export])) {
      display: block !important;
      min-height: 0 !important;
    }

    /* dark mode would otherwise print light text on white paper */
    :global(html:has([data-retro-export])),
    :global(body:has([data-retro-export])) {
      background: #fff !important;
    }

    :global([data-retro-export]),
    :global([data-retro-export] *) {
      color: #000 !important;
    }
  }
</style>
