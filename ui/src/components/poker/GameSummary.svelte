<script lang="ts">
  import { Download, ClipboardCopy } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { formatDuration, type GameSummary, type StoryResult } from './gameResults';

  interface Props {
    summary: GameSummary;
    onDownloadCsv: () => void;
    onCopyMarkdown: () => void;
  }

  let { summary, onDownloadCsv, onCopyMarkdown }: Props = $props();

  const counts = $derived([
    { key: 'pointed', label: $LL.pokerSummaryPointed(), value: summary.pointed },
    { key: 'skipped', label: $LL.skipped(), value: summary.skipped },
    { key: 'unpointed', label: $LL.pokerSummaryUnpointed(), value: summary.unpointed },
    { key: 'points', label: $LL.pokerSummaryTotalPoints(), value: summary.totalPoints },
  ]);
</script>

{#snippet storyList(title: string, stories: Array<StoryResult>, detail: (r: StoryResult) => string, testId: string)}
  {#if stories.length > 0}
    <div data-testid={testId}>
      <div class="font-bold text-gray-700 dark:text-gray-300 mb-1">{title}</div>
      <ol class="list-decimal ps-5 dark:text-gray-300">
        {#each stories as r (r.id)}
          <li><span class="break-words">{r.name}</span> <span class="font-bold">{detail(r)}</span></li>
        {/each}
      </ol>
    </div>
  {/if}
{/snippet}

<div class="mb-4 lg:mb-6 rounded-lg bg-white dark:bg-gray-800 shadow-lg p-4" data-testid="game-summary">
  <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
    <h2 class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.pokerSummary()}</h2>
    <div class="flex flex-wrap gap-2">
      <HollowButton color="blue" onClick={onDownloadCsv} testid="summary-download-csv">
        <Download class="inline-block w-5 h-5 me-1" />{$LL.pokerDownloadCsv()}
      </HollowButton>
      <HollowButton color="blue" onClick={onCopyMarkdown} testid="summary-copy-markdown">
        <ClipboardCopy class="inline-block w-5 h-5 me-1" />{$LL.pokerCopyMarkdown()}
      </HollowButton>
    </div>
  </div>

  <dl class="grid grid-cols-2 md:grid-cols-4 gap-4 mb-4">
    {#each counts as c (c.key)}
      <div class="rounded-lg bg-gray-100 dark:bg-gray-700 p-3 text-center" data-testid="summary-{c.key}">
        <dd class="text-3xl font-rajdhani font-semibold dark:text-white">{c.value}</dd>
        <dt class="text-sm text-gray-700 dark:text-gray-300">{c.label}</dt>
      </div>
    {/each}
  </dl>

  <div class="grid gap-4 md:grid-cols-2">
    {@render storyList(
      $LL.pokerSummaryLowestAgreement(),
      summary.lowestAgreement,
      r => `${r.agreement}%`,
      'summary-lowest',
    )}
    {@render storyList(
      $LL.pokerSummaryLongest(),
      summary.longest,
      r => formatDuration(r.timeSpentSec),
      'summary-longest',
    )}
  </div>
</div>
