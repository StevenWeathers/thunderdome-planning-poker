<script lang="ts">
  import { ChevronRight, CircleCheck, TriangleAlert } from '@lucide/svelte';
  import LL from '../../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../../config';
  import { backgroundJobNames, deliveryQueueNames, isEmailQueue } from '../names';

  import type { DashboardReads } from '../../../types/admin-dashboard';
  import type { JobStatus } from '../../../types/system';

  interface Props {
    reads: DashboardReads;
  }

  let { reads }: Props = $props();

  // a run records its error and its end at once, so an error that isn't older than the latest end is that run's
  const latestRunFailed = (job: JobStatus) =>
    !!job.lastErrorAt && !!job.lastFinishedAt && Date.parse(job.lastErrorAt) >= Date.parse(job.lastFinishedAt);

  const queueLink = (queue: string) => `${appRoutes.adminDelivery}?queue=${queue}`;

  let items = $derived.by(() => {
    const found: { key: string; text: string; href: string }[] = [];
    const tickets = reads.overview.data?.openSupportTicketCount;
    if (tickets) {
      found.push({
        key: 'tickets',
        text: $LL.dashboardTickets({ count: tickets }),
        href: appRoutes.adminSupportTickets,
      });
    }

    const delivery = reads.delivery.data;
    const queueNames = deliveryQueueNames($LL);
    for (const { queue, failed } of delivery?.queues ?? []) {
      if (!failed) continue;
      found.push({
        key: `queue-${queue}`,
        text: $LL.dashboardDeliveryFailed({ queue: queueNames[queue], count: failed }),
        href: queueLink(queue),
      });
    }
    // without SMTP queued email is never sent, and may never show as failed
    if (delivery && !delivery.smtpEnabled) {
      const waiting = delivery.queues.filter(q => q.pending && isEmailQueue(q.queue));
      if (waiting.length) {
        found.push({
          key: 'smtp',
          text: $LL.dashboardSmtpOff({ count: waiting.reduce((total, q) => total + q.pending, 0) }),
          href: queueLink(waiting[0].queue),
        });
      }
    }

    const system = reads.system.data;
    const jobNames = backgroundJobNames($LL);
    for (const job of system?.jobRunsRead ? system.jobs : []) {
      if (!job.enabled || (!job.late && !latestRunFailed(job))) continue;
      const name = { job: jobNames[job.name] ?? job.name };
      found.push({
        key: `job-${job.name}`,
        text: latestRunFailed(job) ? $LL.dashboardJobFailed(name) : $LL.dashboardJobLate(name),
        href: appRoutes.adminSystem,
      });
    }

    const near = reads.storage.data?.nearLimitCount;
    // only projects and wikis store files
    if (near && (AppConfig.FeatureProject || AppConfig.FeatureWiki)) {
      found.push({ key: 'storage', text: $LL.dashboardStorage({ count: near }), href: appRoutes.adminStorage });
    }

    return found;
  });

  let unchecked = $derived(
    [
      { failed: reads.overview.failed, text: $LL.dashboardCheckTickets() },
      { failed: reads.delivery.failed, text: $LL.dashboardCheckDelivery() },
      {
        failed: reads.system.failed || reads.system.data?.jobRunsRead === false,
        text: $LL.dashboardCheckJobs(),
      },
      { failed: reads.storage.failed, text: $LL.dashboardCheckStorage() },
    ].filter(check => check.failed),
  );
  let checking = $derived(Object.values(reads).some(read => !read.data && !read.failed));
</script>

<section
  class="mb-6 rounded-lg border border-gray-200 bg-white p-4 shadow-sm dark:border-gray-700 dark:bg-gray-800"
  aria-labelledby="attention-title"
  data-testid="attention"
>
  <h2 id="attention-title" class="mb-3 font-rajdhani text-xl font-semibold uppercase dark:text-white">
    {$LL.dashboardAttention()}
  </h2>

  {#if items.length}
    <ul class="divide-y divide-gray-200 dark:divide-gray-700">
      {#each items as item (item.key)}
        <li>
          <a
            href={item.href}
            class="flex items-center gap-3 py-2 text-gray-900 hover:text-blue-700 dark:text-white dark:hover:text-sky-400"
          >
            <TriangleAlert class="h-5 w-5 shrink-0 text-amber-600 dark:text-amber-400" aria-hidden="true" />
            <span class="grow" dir="auto">{item.text}</span>
            <ChevronRight class="h-4 w-4 shrink-0 rtl:rotate-180" aria-hidden="true" />
          </a>
        </li>
      {/each}
    </ul>
  {/if}

  {#each unchecked as check (check.text)}
    <p class="py-1 text-red-600 dark:text-red-400" role="alert">{check.text}</p>
  {/each}

  {#if checking}
    <p class="py-1 text-gray-600 dark:text-gray-400">{$LL.dashboardChecking()}</p>
  {:else if !items.length && !unchecked.length}
    <p class="flex items-center gap-3 py-1 text-gray-700 dark:text-gray-300">
      <CircleCheck class="h-5 w-5 shrink-0 text-green-600 dark:text-green-400" aria-hidden="true" />
      {$LL.dashboardAllClear()}
    </p>
  {/if}
</section>
