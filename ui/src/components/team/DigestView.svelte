<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import HollowButton from '../global/HollowButton.svelte';
  import RichText from '../workitem/RichText.svelte';
  import SolidButton from '../global/SolidButton.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DigestItems, TeamDigest } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the team's API path, which differs by whether an organization or department owns it */
    apiPrefix: string;
  }

  let { xfetch, notifications, apiPrefix }: Props = $props();

  let period = $state<'daily' | 'weekly'>('daily');
  let digest = $state<TeamDigest | null>(null);

  const isEmpty = $derived(
    !!digest &&
      digest.checkinTotal === 0 &&
      digest.itemsCompleted.total + digest.itemsStarted.total + digest.itemsBlocked.total + digest.itemsAdded.total ===
        0,
  );
  const itemLists = $derived<{ testid: string; title: string; list: DigestItems }[]>(
    digest
      ? [
          { testid: 'completed', title: $LL.digestCompleted(), list: digest.itemsCompleted },
          { testid: 'started', title: $LL.digestStarted(), list: digest.itemsStarted },
          { testid: 'blocked', title: $LL.digestBlocked(), list: digest.itemsBlocked },
          { testid: 'added', title: $LL.digestAdded(), list: digest.itemsAdded },
        ].filter(entry => entry.list.total > 0)
      : [],
  );

  function load(next: 'daily' | 'weekly') {
    period = next;
    xfetch(`${apiPrefix}/digest?period=${next}`)
      .then(res => res.json())
      .then(result => {
        digest = result.data;
      })
      .catch(() => {
        notifications.danger($LL.digestGetError());
      });
  }

  onMount(() => load('daily'));
</script>

<section class="bg-white dark:bg-gray-800 shadow-lg rounded-lg p-4 md:p-6 mb-4" data-testid="digest-view">
  <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
    <h2 class="font-semibold font-rajdhani uppercase text-xl dark:text-white">{$LL.digestTitle()}</h2>
    <div class="flex gap-2">
      {#each [{ key: 'daily', label: $LL.digestDaily() }, { key: 'weekly', label: $LL.digestWeekly() }] as const as choice (choice.key)}
        {#if period === choice.key}
          <SolidButton additionalClasses="text-sm" onClick={() => load(choice.key)}>{choice.label}</SolidButton>
        {:else}
          <HollowButton additionalClasses="text-sm" onClick={() => load(choice.key)}>{choice.label}</HollowButton>
        {/if}
      {/each}
    </div>
  </div>

  {#if digest}
    {#if isEmpty}
      <p class="text-gray-600 dark:text-gray-400" data-testid="digest-empty">{$LL.digestEmpty()}</p>
    {/if}

    {#if digest.checkinTotal > 0}
      <h3 class="font-semibold text-gray-800 dark:text-gray-200 mb-1">{$LL.digestCheckins()}</h3>
      <p class="text-sm text-gray-600 dark:text-gray-400 mb-2" data-testid="digest-checkin-summary">
        {$LL.digestCheckinSummary({
          total: digest.checkinTotal,
          goals: digest.goalsMetTotal,
          blockers: digest.blockerTotal,
        })}
      </p>
      <ul class="space-y-3 mb-5">
        {#each digest.checkins as checkin, index (index)}
          <li class="text-sm dark:text-gray-300" data-testid="digest-checkin">
            <span class="font-semibold" dir="auto">{checkin.name}</span>
            <span class="text-gray-500 dark:text-gray-400">{checkin.checkinDate}</span>
            {#if checkin.goalsMet}
              <span class="ms-1 text-green-600 dark:text-lime-400">{$LL.digestGoalsMet()}</span>
            {/if}
            <dl class="mt-1 grid grid-cols-[auto_1fr] gap-x-3">
              {#if checkin.yesterday}
                <dt class="text-gray-500 dark:text-gray-400">{$LL.digestYesterday()}</dt>
                <dd dir="auto"><RichText html={checkin.yesterday} testid="digest-checkin-yesterday" /></dd>
              {/if}
              {#if checkin.today}
                <dt class="text-gray-500 dark:text-gray-400">{$LL.digestToday()}</dt>
                <dd dir="auto"><RichText html={checkin.today} testid="digest-checkin-today" /></dd>
              {/if}
              {#if checkin.blockers}
                <dt class="text-red-600 dark:text-red-400">{$LL.digestBlockers()}</dt>
                <dd dir="auto"><RichText html={checkin.blockers} testid="digest-checkin-blockers" /></dd>
              {/if}
            </dl>
          </li>
        {/each}
      </ul>
      {#if digest.checkinTotal > digest.checkins.length}
        <p class="text-sm text-gray-500 dark:text-gray-400 mb-5">
          {$LL.digestMore({ count: digest.checkinTotal - digest.checkins.length })}
        </p>
      {/if}
    {/if}

    {#each itemLists as entry (entry.testid)}
      <div class="mb-5" data-testid="digest-{entry.testid}">
        <h3 class="font-semibold text-gray-800 dark:text-gray-200 mb-1">{entry.title} ({entry.list.total})</h3>
        <ul class="text-sm dark:text-gray-300 space-y-1">
          {#each entry.list.items as item (item.id)}
            <li>
              <a
                class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
                href="{appRoutes.projects}/{item.projectId}/items/{item.id}"
              >
                {item.key}
              </a>
              <span dir="auto">{item.title}</span>
              <span class="text-gray-500 dark:text-gray-400" dir="auto">{item.projectName}, {item.status}</span>
            </li>
          {/each}
        </ul>
        {#if entry.list.total > entry.list.items.length}
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">
            {$LL.digestMore({ count: entry.list.total - entry.list.items.length })}
          </p>
        {/if}
      </div>
    {/each}
  {/if}
</section>
