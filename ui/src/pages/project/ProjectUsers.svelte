<script lang="ts">
  import { onMount } from 'svelte';
  import { user } from '../../stores';
  import { appRoutes } from '../../config';
  import { validateUserIsAdmin, validateUserIsRegistered } from '../../validationUtils';
  import LL from '../../i18n/i18n-svelte';
  import ProjectPageLayout from '../../components/project/ProjectPageLayout.svelte';
  import UsersList from '../../components/team/UsersList.svelte';
  import InvitesList from '../../components/team/InvitesList.svelte';
  import ProjectTeams from '../../components/project/ProjectTeams.svelte';
  import HollowButton from '../../components/global/HollowButton.svelte';
  import DeleteConfirmation from '../../components/global/DeleteConfirmation.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    projectId: string;
  }

  let { xfetch, router, notifications, projectId }: Props = $props();

  const usersPageLimit = 1000;
  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let projectName = $state('');
  let users = $state<any[]>([]);
  let isAdmin = $state(false);
  // only organization and department projects have a list of teams
  let hasTeams = $state(false);
  // reloads the invites after one is sent
  let invitesVersion = $state(0);

  // only someone added to the project themselves has anything to leave
  let canLeave = $state(false);
  let canManage = $state(false);
  let disabledFeatures = $state<ProjectFeature[]>();
  let showLeave = $state(false);

  function toggleLeave() {
    showLeave = !showLeave;
  }

  function leaveProject() {
    xfetch(`/api/users/${$user.id}/projects/${projectId}`, { method: 'DELETE' })
      .then(function () {
        notifications.success($LL.projectLeft());
        router.route(appRoutes.projects);
      })
      .catch(function () {
        showLeave = false;
        notifications.danger($LL.projectLeaveError());
      });
  }

  function getUsers() {
    xfetch(`${projectPrefix}/users?limit=${usersPageLimit}&offset=0`)
      .then(res => res.json())
      .then(function (result) {
        users = result.data;
        invitesVersion += 1;
      })
      .catch(function () {
        notifications.danger($LL.teamGetUsersError());
      });
  }

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    xfetch(projectPrefix)
      .then(res => res.json())
      .then(function (result) {
        projectName = result.data.name;
        hasTeams = !result.data.teamId && Boolean(result.data.organizationId || result.data.departmentId);
        isAdmin = result.meta?.role === 'ADMIN' || validateUserIsAdmin($user);
        canLeave = Boolean(result.meta?.canLeave);
        canManage = Boolean(result.meta?.canManage);
        disabledFeatures = result.meta?.disabledFeatures;
        getUsers();
      })
      .catch(function () {
        notifications.danger($LL.projectGetError());
      });
  });
  import type { ProjectFeature } from '../../types/project';
</script>

<svelte:head>
  <title>{$LL.users()} {projectName} | {$LL.appName()}</title>
</svelte:head>

<ProjectPageLayout activePage="users" {projectId} {canManage} {disabledFeatures}>
  <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
    <h1 class="text-3xl font-semibold font-rajdhani dark:text-white break-words">
      {$LL.project()}
      {projectName}
    </h1>
    {#if canLeave}
      <HollowButton color="red" onClick={toggleLeave} testid="project-leave">{$LL.projectLeave()}</HollowButton>
    {/if}
  </div>

  {#if showLeave}
    <DeleteConfirmation
      toggleDelete={toggleLeave}
      handleDelete={leaveProject}
      permanent={false}
      confirmText={$LL.projectLeaveConfirm()}
      confirmBtnText={$LL.projectLeave()}
    />
  {/if}

  {#if hasTeams}
    <ProjectTeams {xfetch} {notifications} {projectPrefix} {isAdmin} />
  {/if}

  {#if isAdmin}
    <div class="w-full mb-6 lg:mb-8">
      {#key invitesVersion}
        <InvitesList {xfetch} {router} {notifications} {getUsers} pageType="project" teamPrefix={projectPrefix} />
      {/key}
    </div>
  {/if}

  <UsersList {users} {getUsers} {xfetch} {notifications} {isAdmin} pageType="project" teamPrefix={projectPrefix} />
</ProjectPageLayout>
