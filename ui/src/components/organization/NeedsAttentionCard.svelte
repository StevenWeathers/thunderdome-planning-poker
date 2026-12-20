<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import OverviewCard from './OverviewCard.svelte';
  import { AppConfig, appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OrganizationAttention, OrganizationAttentionPlace } from '../../types/organization';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  type Entry = {
    id: string;
    title: string;
    count: number;
    /** where all of them are resolved, when that is one page */
    href?: string;
    /** what is counted, one that has no page of its own to link to only named */
    places: { name: string; href?: string; id: string }[];
  };

  let attention: OrganizationAttention | undefined = $state.raw();

  const orgRoute = $derived(`${appRoutes.organization}/${organizationId}`);

  const placeRoute = ({ departmentId, teamId }: OrganizationAttentionPlace) =>
    `${orgRoute}${departmentId ? `/department/${departmentId}` : ''}${teamId ? `/team/${teamId}` : ''}`;

  // the organization and its teams list their users on a page of their own, a department on its front page
  const usersRoute = (place: OrganizationAttentionPlace) =>
    place.departmentId && !place.teamId ? placeRoute(place) : `${placeRoute(place)}/users`;

  const byPlace = (
    id: string,
    title: string,
    places: OrganizationAttentionPlace[],
    href: (place: OrganizationAttentionPlace) => string,
  ): Entry => ({
    id,
    title,
    count: places.reduce((sum, place) => sum + place.count, 0),
    places: places.map(place => ({ id: href(place), name: place.name, href: href(place) })),
  });

  const entries = $derived.by(() => {
    if (!attention) {
      return [];
    }
    const listed: Entry[] = [
      byPlace('pending-invites', $LL.organizationAttentionPendingInvites(), attention.pendingInvites, usersRoute),
      byPlace('expired-invites', $LL.organizationAttentionExpiredInvites(), attention.expiredInvites, usersRoute),
      {
        id: 'no-team',
        title: $LL.organizationAttentionNoTeam(),
        count: attention.membersWithoutTeam.length,
        // they are added to a team from the team, so who they are is named here
        href: `${orgRoute}/teams`,
        places: attention.membersWithoutTeam,
      },
      byPlace('no-admin', $LL.organizationAttentionNoAdmin(), attention.teamsWithoutAdmin, usersRoute),
      {
        id: 'credentials',
        title: $LL.organizationAttentionCredentials(),
        // they are listed on the skills page, which comes with projects
        count: AppConfig.FeatureProject ? attention.expiringCredentials : 0,
        href: `${orgRoute}/skills`,
        places: [],
      },
      byPlace(
        'onboardings',
        $LL.organizationAttentionOnboardings(),
        attention.onboardings,
        place => `${placeRoute(place)}/onboarding`,
      ),
    ];

    return listed.filter(entry => entry.count > 0);
  });

  onMount(() => {
    xfetch(`/api/organizations/${organizationId}/needs-attention`)
      .then(res => res.json())
      .then(result => {
        attention = result.data;
      })
      .catch(() => {
        notifications.danger($LL.organizationAttentionError());
      });
  });
</script>

{#if entries.length}
  <OverviewCard
    id="organization-needs-attention"
    title={$LL.organizationAttentionTitle()}
    class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6"
  >
    {#each entries as entry (entry.id)}
      <div class="min-w-0" role="group" aria-labelledby="organization-attention-{entry.id}">
        <h3 id="organization-attention-{entry.id}" class="text-sm font-medium text-gray-500 dark:text-gray-400">
          {entry.title}
        </h3>
        <p class="mb-1 text-2xl font-semibold text-gray-800 dark:text-white">
          {#if entry.href}
            <a href={entry.href} class="text-blue-600 dark:text-sky-400 hover:underline">{entry.count}</a>
          {:else}
            {entry.count}
          {/if}
        </p>
        {#if entry.places.length}
          <ul class="max-h-40 space-y-1 overflow-y-auto">
            {#each entry.places as place (place.id)}
              <li>
                {#if place.href}
                  <a href={place.href} class="block break-words text-blue-600 dark:text-sky-400 hover:underline">
                    {place.name}
                  </a>
                {:else}
                  <span class="block break-words text-gray-800 dark:text-gray-200">{place.name}</span>
                {/if}
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {/each}
  </OverviewCard>
{/if}
