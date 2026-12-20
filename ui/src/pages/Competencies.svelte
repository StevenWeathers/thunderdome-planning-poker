<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../stores';
  import LL from '../i18n/i18n-svelte';
  import { appRoutes } from '../config';
  import { validateUserIsRegistered } from '../validationUtils';
  import PageLayout from '../components/PageLayout.svelte';
  import { organizationFromAddress } from '../components/growth/myGrowth';
  import SelectInput from '../components/forms/SelectInput.svelte';
  import CompetencyLibrary from '../components/competency/CompetencyLibrary.svelte';

  import type { NotificationService } from '../types/notifications';
  import type { ApiClient } from '../types/apiclient';
  import type { CompetencyOrganization } from '../types/competency';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
  }

  let { xfetch, router, notifications }: Props = $props();

  const signedIn = $derived(!!$user.id && validateUserIsRegistered($user));

  let organizations = $state.raw<CompetencyOrganization[] | null>(null);
  let organizationId = $state('');

  onMount(() => {
    if (!signedIn) {
      router.route(appRoutes.login);
      return;
    }
    xfetch('/api/competency-organizations')
      .then(res => res.json())
      .then(result => {
        organizations = result.data;
        organizationId = organizationFromAddress(window.location.search, result.data);
      })
      .catch(() => notifications.danger($LL.competencyLoadError()));
  });
</script>

<svelte:head>
  <title>{$LL.competencies()} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-3xl">
    <h1 class="mb-2 text-3xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.competencies()}</h1>
    <p class="text-gray-600 dark:text-gray-400">{$LL.competenciesHelp()}</p>
    {#if organizations && organizations.length === 0}
      <p class="mt-4 text-gray-700 dark:text-gray-300">{$LL.competenciesUnavailable()}</p>
    {:else if organizations}
      {#if organizations.length > 1}
        <div class="mt-4">
          <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="competencyOrganization">
            {$LL.organization()}
          </label>
          <SelectInput bind:value={organizationId} id="competencyOrganization">
            {#each organizations as organization (organization.id)}
              <option value={organization.id}>{organization.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      {#if organizationId}
        {#key organizationId}
          <CompetencyLibrary {xfetch} {notifications} {organizationId} />
        {/key}
      {/if}
    {/if}
  </div>
</PageLayout>
