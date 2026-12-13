<script lang="ts">
  import { onMount } from 'svelte';

  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { ChevronRight } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import ProjectsList from '../../components/project/ProjectsList.svelte';
  import OrgPageLayout from '../../components/organization/OrgPageLayout.svelte';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: any;
  }

  let { xfetch, router, notifications, organizationId }: Props = $props();

  const projectsPageLimit = 10;
  const orgPrefix = $derived(`/api/organizations/${organizationId}`);

  let organization = $state({
    id: '',
    name: '',
    createdDate: '',
    updateDate: '',
    subscribed: false,
  });

  $effect(() => {
    organization.id = organizationId;
  });
  let projectCount = $state(0);
  let projectsPage = $state(1);
  let showArchived = $state(false);
  let showFavorites = $state(false);
  let projects = $state([]);
  let role = $state('MEMBER');
  let isEntityAdmin = $state(false);

  function getOrganization() {
    xfetch(orgPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        role = result.data.role;

        if (role === 'ADMIN') {
          isEntityAdmin = true;
        }

        getProjects();
      })
      .catch(function () {
        notifications.danger($LL.organizationGetError());
      });
  }

  function getProjects() {
    const projectsOffset = (projectsPage - 1) * projectsPageLimit;
    xfetch(`${orgPrefix}/projects?limit=${projectsPageLimit}&offset=${projectsOffset}&archived=${showArchived}&favorites=${showFavorites}`)
      .then(res => res.json())
      .then(function (result) {
        projects = result.data;
        projectCount = result.meta.count;
      })
      .catch(function () {
        notifications.danger($LL.projectsGetError());
      });
  }

  const changeProjectsPage = (evt: CustomEvent) => {
    projectsPage = evt.detail;
    getProjects();
  };

  onMount(async () => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    getOrganization();
  });
</script>

<svelte:head>
  <title>{$LL.projects()} {organization.name} | {$LL.appName()}</title>
</svelte:head>

<OrgPageLayout activePage="projects" {organizationId}>
  <h1 class="mb-4 text-3xl font-semibold font-rajdhani dark:text-white">
    <span class="uppercase">{$LL.organization()}</span>
    <ChevronRight class="w-8 h-8 inline-block" />
    {organization.name}
    <ChevronRight class="w-8 h-8 inline-block" />
    {$LL.projects()}
  </h1>

  {#if AppConfig.FeatureProject}
    <div class="mt-8">
      <ProjectsList
        subscribed={organization.subscribed}
        {router}
        {xfetch}
        {notifications}
        {projects}
        apiPrefix={orgPrefix}
        {getProjects}
        bind:showArchived
          bind:showFavorites
        workloadLink="{appRoutes.organization}/{organizationId}/workload"
        changePage={changeProjectsPage}
        {projectCount}
        {projectsPage}
        {projectsPageLimit}
        {organizationId}
        {isEntityAdmin}
      />
    </div>
  {/if}
</OrgPageLayout>
