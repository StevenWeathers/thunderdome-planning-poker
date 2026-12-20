<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import { organizationFromAddress } from '../components/growth/myGrowth';
  import SelectInput from '../components/forms/SelectInput.svelte';
  import GrowthProfile from '../components/growth/GrowthProfile.svelte';

  import type { NotificationService } from '../types/notifications';
  import type { ApiClient } from '../types/apiclient';
  import type { GrowthOrganization, GrowthPerson } from '../types/growth';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));

  let organizations = $state.raw<GrowthOrganization[] | null>(null);
  let organizationId = $state('');
  let people = $state.raw<GrowthPerson[]>([]);
  /** empty for one's own */
  let userId = $state('');

  const data = (url: string) =>
    xfetch(url)
      .then(res => res.json())
      .then(result => result.data);
  const failed = () => notifications.danger($LL.growthLoadError());

  function loadPeople() {
    userId = '';
    people = [];
    if (organizationId) {
      const asked = organizationId;
      data(`/api/organizations/${asked}/growth-people`).then(found => {
        // the answer for an organization since left is no use
        if (asked === organizationId) people = found;
      }, failed);
    }
  }

  onMount(() => {
    if (!signedIn) {
      router.route(appRoutes.login);
      return;
    }
    data('/api/growth-organizations').then(found => {
      organizations = found;
      organizationId = organizationFromAddress(window.location.search, found);
      loadPeople();
    }, failed);
  });
</script>

<svelte:head>
  <title>{$LL.growth()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-3xl">
    <h1 class="mb-2 text-3xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.growth()}</h1>
    <p class="text-gray-600 dark:text-gray-400">{$LL.growthHelp()}</p>
    {#if organizations && organizations.length === 0}
      <p class="mt-4 text-gray-700 dark:text-gray-300">{$LL.growthUnavailable()}</p>
    {:else if organizations}
      {#if organizations.length > 1}
        <div class="mt-4">
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="growthOrganization">
            {$LL.organization()}
          </label>
          <SelectInput bind:value={organizationId} onchange={loadPeople} id="growthOrganization">
            {#each organizations as organization (organization.id)}
              <option value={organization.id}>{organization.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      {#if people.length > 0}
        <div class="mt-4">
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="growthPerson">
            {$LL.growthPerson()}
          </label>
          <SelectInput bind:value={userId} id="growthPerson">
            <option value="">{$user.name}</option>
            {#each people as person (person.id)}
              <option value={person.id}>{person.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      {#if organizationId}
        {#key `${organizationId}/${userId}`}
          <GrowthProfile {xfetch} {notifications} {organizationId} {userId} />
        {/key}
      {/if}
    {/if}
  </div>
</PageLayout>
