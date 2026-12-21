<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsAdmin } from '../../validationUtils';
  import AdminPageLayout from '../../components/admin/AdminPageLayout.svelte';
  import StatisticsSection from '../../components/admin/statistics/StatisticsSection.svelte';
  import { statisticSections } from '../../components/admin/statistics/sections';

  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
  }

  let { xfetch, router }: Props = $props();

  let sections = $derived(statisticSections($LL, AppConfig).filter(section => section.enabled));
  // nothing is read until it is known the page may be shown
  let allowed = $state(false);

  onMount(() => {
    if (!$user.id) {
      router.route(appRoutes.login);
      return;
    }
    if (!validateUserIsAdmin($user)) {
      router.route(appRoutes.landing);
      return;
    }

    allowed = true;
  });
</script>

<svelte:head>
  <title>{$LL.adminPageStatistics()} {$LL.admin()} | {$LL.appName()}</title>
</svelte:head>

<AdminPageLayout activePage="statistics">
  <h1 class="mb-4 font-rajdhani text-3xl font-semibold uppercase dark:text-white">{$LL.adminPageStatistics()}</h1>

  {#if allowed}
    {#each sections as section (section.area)}
      <StatisticsSection {section} {xfetch} startOpen={section.area === 'users'} />
    {/each}
  {/if}
</AdminPageLayout>
