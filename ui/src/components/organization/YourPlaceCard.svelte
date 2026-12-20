<script lang="ts">
  import { onMount } from 'svelte';

  import LL from '../../i18n/i18n-svelte';
  import EntityTile from '../global/EntityTile.svelte';
  import { logoSrc } from '../global/entityColor';
  import { scopeApiPrefix, useScopeFeatures } from '../settings/featureVisibility.svelte';
  import { orgProfilesEnabled } from './orgProfiles.svelte';
  import { appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OrganizationPlace } from '../../types/organization';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
  }

  let { xfetch, notifications, organizationId }: Props = $props();

  let place: OrganizationPlace | undefined = $state();

  const orgPrefix = $derived(scopeApiPrefix({ organizationId }));
  const orgRoute = $derived(`${appRoutes.organization}/${organizationId}`);
  const visible = useScopeFeatures(() => orgPrefix);
  // people are only linked where there is a profile to open, which is a page of the directory
  const profiles = $derived(orgProfilesEnabled(orgPrefix) && visible('directory'));

  let groups = $derived(
    [
      {
        title: $LL.departments(),
        items: (place?.departments ?? []).map(d => ({
          ...d,
          href: `${orgRoute}/department/${d.id}`,
          api: `${orgPrefix}/departments/${d.id}`,
        })),
      },
      {
        title: $LL.teams(),
        items: (place?.teams ?? []).map(t => ({
          ...t,
          href: `${orgRoute}${t.departmentId ? `/department/${t.departmentId}` : ''}/team/${t.id}`,
          api: scopeApiPrefix({ organizationId, departmentId: t.departmentId, teamId: t.id }),
        })),
      },
    ].filter(group => group.items.length),
  );

  let people = $derived(
    [
      { title: $LL.organizationPlaceReportsTo(), items: place?.managers ?? [] },
      { title: $LL.memberProfileReports(), items: place?.reports ?? [] },
    ].filter(group => group.items.length),
  );

  onMount(() => {
    xfetch(`${orgPrefix}/your-place`)
      .then(res => res.json())
      .then(function (result) {
        place = result.data;
      })
      .catch(function () {
        notifications.danger($LL.organizationPlaceError());
      });
  });
</script>

{#if groups.length || people.length}
  <section class="mb-8" aria-labelledby="organization-your-place">
    <h2 id="organization-your-place" class="mb-3 text-xl font-semibold font-rajdhani uppercase dark:text-white">
      {$LL.organizationPlaceTitle()}
    </h2>
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-6 bg-white dark:bg-gray-700 rounded-lg shadow-sm p-4">
      {#each groups as { title, items } (title)}
        <div class="min-w-0">
          <h3 class="mb-2 text-sm font-medium text-gray-500 dark:text-gray-400">{title}</h3>
          <ul class="space-y-2">
            {#each items as item (item.id)}
              <li class="flex items-center gap-2">
                <EntityTile name={item.name} color={item.color} logo={logoSrc(item.api, item.logoVersion)} size="md" />
                <a href={item.href} class="truncate font-semibold text-blue-600 dark:text-sky-400 hover:underline">
                  {item.name}
                </a>
              </li>
            {/each}
          </ul>
        </div>
      {/each}
      {#each people as { title, items } (title)}
        <div class="min-w-0">
          <h3 class="mb-2 text-sm font-medium text-gray-500 dark:text-gray-400">{title}</h3>
          <ul class="space-y-2">
            {#each items as person, index (index)}
              <li>
                {#if profiles}
                  <a
                    href="{orgRoute}/people/{person.id}"
                    class="font-semibold text-blue-600 dark:text-sky-400 hover:underline">{person.name}</a
                  >
                {:else}
                  <span class="font-semibold text-gray-800 dark:text-white">{person.name}</span>
                {/if}
                <span class="block text-sm text-gray-500 dark:text-gray-400">{person.roleName}</span>
              </li>
            {/each}
          </ul>
        </div>
      {/each}
    </div>
  </section>
{/if}
