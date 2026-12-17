<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronRight } from '@lucide/svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';
  import FeatureHiddenNotice from '../../components/settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import PageLayout from '../../components/PageLayout.svelte';
  import ProjectsList from '../../components/project/ProjectsList.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    organizationId: string;
    departmentId: string;
  }

  let { xfetch, router, notifications, organizationId, departmentId }: Props = $props();
  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId, departmentId }));

  const projectsPageLimit = 10;
  const deptPrefix = $derived(`/api/organizations/${organizationId}/departments/${departmentId}`);

  let organization = $state({ id: '', name: '', subscribed: false });
  let department = $state({ id: '', name: '' });
  let projects = $state([]);
  let projectCount = $state(0);
  let projectsPage = $state(1);
  let showArchived = $state(false);
  let showFavorites = $state(false);
  let isEntityAdmin = $state(false);

  function getProjects() {
    const offset = (projectsPage - 1) * projectsPageLimit;
    xfetch(`${deptPrefix}/projects?limit=${projectsPageLimit}&offset=${offset}&archived=${showArchived}&favorites=${showFavorites}`)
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

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(deptPrefix)
      .then(res => res.json())
      .then(function (result) {
        organization = result.data.organization;
        department = result.data.department;
        isEntityAdmin = result.data.organizationRole === 'ADMIN' || result.data.departmentRole === 'ADMIN';
        getProjects();
      })
      .catch(function () {
        notifications.danger($LL.departmentGetError());
      });
  });
</script>

<svelte:head>
  <title>{$LL.projects()} {department.name} | {$LL.appName()}</title>
</svelte:head>

<PageLayout>
  {#if visible.hidden('projects')}
    <FeatureHiddenNotice />
  {:else}
  <div class="mb-6 lg:mb-8 dark:text-white">
    <h1 class="text-3xl font-semibold font-rajdhani">
      <span class="uppercase">{$LL.department()}</span>
      <ChevronRight class="w-8 h-8 inline-block" />
      <a
        class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        href="{appRoutes.organization}/{organizationId}/department/{departmentId}"
      >
        {department.name}
      </a>
      <ChevronRight class="w-8 h-8 inline-block" />
      {$LL.projects()}
    </h1>
    <div class="text-xl font-semibold font-rajdhani">
      <span class="uppercase">{$LL.organization()}</span>
      <ChevronRight class="inline-block" />
      <a
        class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        href="{appRoutes.organization}/{organizationId}"
      >
        {organization.name}
      </a>
    </div>
  </div>

  <ProjectsList
    subscribed={organization.subscribed}
    {router}
    {xfetch}
    {notifications}
    {projects}
    apiPrefix={deptPrefix}
    {getProjects}
        bind:showArchived
          bind:showFavorites
    workloadLink="{appRoutes.organization}/{organizationId}/department/{departmentId}/workload"
    changePage={changeProjectsPage}
    {projectCount}
    {projectsPage}
    {projectsPageLimit}
    {organizationId}
    {departmentId}
    {isEntityAdmin}
  />
  {/if}
</PageLayout>
