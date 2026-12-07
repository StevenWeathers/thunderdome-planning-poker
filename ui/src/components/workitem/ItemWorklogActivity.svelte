<script lang="ts">
  import { untrack } from 'svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import RichText from './RichText.svelte';
  import WorklogEstimate from './WorklogEstimate.svelte';
  import { formatDuration } from './worklogTime';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemWorklog } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    originalEstimateHours?: number;
    /** changes when the item does, which reads the work log again */
    version?: string;
    /** opens where work is logged and changed, left out for those who can't */
    onLog?: () => void;
  }

  let { xfetch, notifications, projectPrefix, itemId, originalEstimateHours = 0, version = '', onLog }: Props = $props();

  let worklog = $state<ItemWorklog | null>(null);
  // only the answer to the latest request is used
  let latest = 0;

  function load() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/worklog`)
      .then(res => res.json())
      .then(result => {
        if (request === latest && result.data) {
          worklog = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemWorklogLoadError());
      });
  }

  $effect(() => {
    version;
    untrack(load);
  });

  // moments are read in the time zone of whoever looks
  const moment = (value: string) =>
    new Date(value).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
</script>

<div class="pt-4" data-testid="item-worklog-activity">
  {#if worklog}
    <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
      <dl class="flex flex-wrap gap-x-8 gap-y-1 text-gray-700 dark:text-gray-300">
        <div class="flex gap-2">
          <dt class="font-semibold">{$LL.workItemWorklogLogged()}</dt>
          <dd data-testid="item-worklog-activity-total">{formatDuration(worklog.totalMinutes)}</dd>
        </div>
        <WorklogEstimate {originalEstimateHours} totalMinutes={worklog.totalMinutes} testidPrefix="item-worklog-activity" />
        <div class="flex gap-2">
          <dt class="font-semibold">{$LL.workItemWorklogRemaining()}</dt>
          <dd>
            {worklog.remainingMinutes === null
              ? $LL.workItemWorklogNotEstimated()
              : formatDuration(worklog.remainingMinutes)}
          </dd>
        </div>
      </dl>
      {#if onLog}
        <HollowButton onClick={onLog} testid="item-worklog-activity-log">{$LL.workItemWorklogLog()}</HollowButton>
      {/if}
    </div>

    {#if worklog.entries.length}
      <ul class="divide-y divide-gray-200 rounded-lg bg-white px-4 shadow dark:divide-gray-700 dark:bg-gray-800">
        {#each worklog.entries as entry (entry.id)}
          <li class="py-3" data-testid="item-worklog-activity-entry">
            <div class="font-medium dark:text-white">
              {formatDuration(entry.timeSpentMinutes)}
              {#if entry.remainingMinutes !== null}
                <span class="font-normal text-gray-500 dark:text-gray-400">
                  · {$LL.workItemWorklogRemainingAfter({ time: formatDuration(entry.remainingMinutes) })}
                </span>
              {/if}
            </div>
            <div class="text-sm text-gray-500 dark:text-gray-400">
              <span>{entry.author ? entry.author.name : $LL.commentDeletedUser()}</span>
              <span aria-hidden="true">·</span>
              <time datetime={entry.startedAt}>{moment(entry.startedAt)}</time>
            </div>
            {#if entry.description}
              <RichText html={entry.description} class="mt-1 text-gray-700 dark:text-gray-300" />
            {/if}
          </li>
        {/each}
      </ul>
    {:else}
      <p class="text-gray-500 dark:text-gray-400" data-testid="item-worklog-activity-empty">
        {$LL.workItemWorklogEmpty()}
      </p>
    {/if}
  {/if}
</div>
