<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import OverviewCard from './OverviewCard.svelte';
  import { instanceHasFeature, scopeApiPrefix, useScopeFeatures } from '../settings/featureVisibility.svelte';
  import { formatDay } from '../reviewCycle/reviewCycles';
  import { formatDayForInput, subtractDays } from '../../dateUtils';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Holiday } from '../../types/availability';
  import type { ReviewParticipation } from '../../types/reviewCycle';
  import type { Shoutout } from '../../types/shoutout';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  const holidayDaysAhead = 30;
  const shoutoutDaysBack = 7;
  const shoutoutsShown = 3;

  let holidays = $state.raw<Holiday[]>([]);
  let shoutouts = $state.raw<Shoutout[]>([]);
  let cycles = $state.raw<ReviewParticipation[]>([]);

  const orgPrefix = $derived(scopeApiPrefix({ organizationId }));
  const orgRoute = $derived(`${appRoutes.organization}/${organizationId}`);
  const visible = useScopeFeatures(() => orgPrefix);

  const showHolidays = $derived(visible('availability') && holidays.length > 0);
  const showShoutouts = $derived(visible('shoutouts') && shoutouts.length > 0);
  const showCycles = $derived(visible('reviews') && cycles.length > 0);

  function get<T>(url: string): Promise<T> {
    return xfetch(url)
      .then(res => res.json())
      .then(result => result.data);
  }

  onMount(() => {
    const requests: Promise<void>[] = [
      get<Shoutout[]>(`/api/shoutouts?audienceType=organization&audienceId=${organizationId}&limit=10`)
        .then(listed => {
          const since = subtractDays(new Date(), shoutoutDaysBack);
          // one everybody praised has hidden their name from is nothing to share around
          shoutouts = listed
            .filter(s => s.recipients.length > 0 && new Date(s.createdDate) >= since)
            .slice(0, shoutoutsShown);
        })
        .catch(error => {
          // the organization has them turned off
          if (error?.[1]?.status !== 404) {
            throw error;
          }
        }),
      get<ReviewParticipation[]>('/api/my-review-cycles').then(listed => {
        cycles = listed.filter(c => !c.closed && c.organizationId.toLowerCase() === organizationId.toLowerCase());
      }),
    ];
    if (instanceHasFeature('availability')) {
      requests.push(
        get<Holiday[]>(`${orgPrefix}/holidays`).then(listed => {
          const from = formatDayForInput(new Date());
          const to = formatDayForInput(subtractDays(new Date(), -holidayDaysAhead));
          holidays = listed.filter(h => h.date >= from && h.date <= to);
        }),
      );
    }

    // one failure is told once, and leaves the rest showing
    void Promise.allSettled(requests).then(results => {
      if (results.some(result => result.status === 'rejected')) {
        notifications.danger($LL.organizationThisWeekError());
      }
    });
  });
</script>

{#snippet heading(title: string, href: string)}
  <h3 class="mb-2 text-sm font-medium">
    <a {href} class="text-gray-500 dark:text-gray-400 hover:underline">{title}</a>
  </h3>
{/snippet}

{#if showHolidays || showShoutouts || showCycles}
  <OverviewCard
    id="organization-this-week"
    title={$LL.organizationThisWeekTitle()}
    class="grid grid-cols-1 lg:grid-cols-3 gap-6"
  >
    {#if showHolidays}
      <div class="min-w-0">
        {@render heading($LL.holidays(), `${orgRoute}/holidays`)}
        <ul class="space-y-2">
          {#each holidays as holiday (holiday.id)}
            <li>
              <span class="block break-words font-semibold text-gray-800 dark:text-white">{holiday.name}</span>
              <time datetime={holiday.date} class="text-sm text-gray-600 dark:text-gray-400">
                {formatDay($locale, holiday.date)}
              </time>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if showShoutouts}
      <div class="min-w-0">
        {@render heading($LL.shoutouts(), `${orgRoute}/shoutouts`)}
        <ul class="space-y-3">
          {#each shoutouts as shoutout (shoutout.id)}
            <li>
              <span class="block font-semibold text-gray-800 dark:text-white">
                <!-- isolated, so the arrow still points to those praised between names of the other direction -->
                <bdi>{shoutout.author?.name ?? $LL.shoutoutFormerMember()}</bdi>
                <span aria-hidden="true" class="inline-block rtl:rotate-180">→</span>
                <bdi>{shoutout.recipients.map(recipient => recipient.name).join(', ')}</bdi>
              </span>
              <span class="line-clamp-2 break-words text-sm text-gray-600 dark:text-gray-400">{shoutout.message}</span>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if showCycles}
      <div class="min-w-0">
        {@render heading($LL.reviewCycles(), appRoutes.myReviews)}
        <ul class="space-y-2">
          {#each cycles as cycle (cycle.id)}
            <li>
              <a
                href={appRoutes.myReviews}
                class="block break-words font-semibold text-blue-600 dark:text-sky-400 hover:underline">{cycle.name}</a
              >
              <span class="text-sm text-gray-600 dark:text-gray-400">
                <!-- a project's reviews cover no period, so are told apart by the project -->
                {#if cycle.project}
                  {cycle.organizationName}
                {:else}
                  {formatDay($locale, cycle.startDate)} – {formatDay($locale, cycle.endDate)}
                {/if}
              </span>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  </OverviewCard>
{/if}
