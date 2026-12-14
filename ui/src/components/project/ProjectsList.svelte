<script lang="ts">
  import Table from '../table/Table.svelte';
  import Badge from '../global/Badge.svelte';
  import RoadmapHealthBadge from '../roadmap/RoadmapHealthBadge.svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';

  import LL from '../../i18n/i18n-svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import CrudActions from '../table/CrudActions.svelte';
  import { validateUserIsAdmin } from '../../validationUtils';
  import { user } from '../../stores';
  import CreateProject from './CreateProject.svelte';
  import ProjectKeyTag from '../global/ProjectKeyTag.svelte';
  import { logoSrc } from '../global/entityColor';
  import ProjectFavoriteButton from './ProjectFavoriteButton.svelte';
  import TableFooter from '../table/TableFooter.svelte';
  import { AppConfig, appRoutes } from '../../config';
  import { Archive, ArchiveRestore } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { RoadmapHealth } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId?: string;
    teamId?: string;
    departmentId?: string;
    isEntityAdmin?: boolean;
    projects?: Project[];
    apiPrefix?: string;
    isAdminPage?: boolean;
    projectCount?: number;
    projectsPage?: number;
    projectsPageLimit?: number;
    /** the page of the work planned across these projects, for the admins of their owner */
    workloadLink?: string;
    /** whether the archived projects are listed too, which the page asks the server for */
    showArchived?: boolean;
    /** whether only the person's favorites are listed, which the page asks the server for */
    showFavorites?: boolean;
    changePage?: (e: CustomEvent) => void;
    getProjects?: () => void;
    /** whether the owner of the projects is subscribed, which importing issues needs */
    subscribed?: boolean;
    router?: any;
  }

  interface Project {
    id: string;
    projectKey: string;
    name: string;
    color?: string;
    logoVersion?: number;
    description?: string;
    organizationId?: string;
    departmentId?: string;
    teamId?: string;
    isPublic?: boolean;
    ownerName?: string;
    ownerOrganizationId?: string;
    ownerOrganizationName?: string;
    createdAt: string;
    archivedAt?: string | null;
    health?: RoadmapHealth;
    /** whether the person marked it, which only the lists made for them say */
    isFavorite?: boolean;
  }

  let {
    xfetch,
    notifications,
    organizationId,
    teamId,
    departmentId,
    isEntityAdmin = false,
    projects = [],
    apiPrefix = '/api',
    isAdminPage = false,
    projectCount = 0,
    projectsPage = $bindable(1),
    projectsPageLimit = 10,
    showArchived = $bindable(false),
    showFavorites = $bindable(false),
    workloadLink = '',
    changePage = (e: CustomEvent) => {},
    getProjects = () => {},
    subscribed = false,
    router,
  }: Props = $props();

  let showAddProject = $state(false);
  let showUpdateProject = $state(false);
  let updateProject = $state<Project>({} as Project);
  let showRemoveProject = $state(false);
  let removeProjectId: string | null = null;
  let showArchiveProject = $state(false);
  let archiveProjectId: string | null = null;

  function handleShowArchived(e: Event) {
    showArchived = (e.currentTarget as HTMLInputElement).checked;
    projectsPage = 1;
    getProjects();
  }

  function handleShowFavorites(e: Event) {
    showFavorites = (e.currentTarget as HTMLInputElement).checked;
    projectsPage = 1;
    getProjects();
  }

  const toggleArchiveProject = (projectId: string | null) => () => {
    showArchiveProject = !showArchiveProject;
    archiveProjectId = projectId;
  };

  // archiving asks first, restoring only gives the project back
  function setProjectArchived(projectId: string | null, archive: boolean) {
    xfetch(`${apiPrefix}/projects/${projectId}/archive`, { method: archive ? 'PUT' : 'DELETE' })
      .then(function () {
        showArchiveProject = false;
        notifications.success(archive ? $LL.projectArchiveSuccess() : $LL.projectRestoreSuccess());
        getProjects();
      })
      .catch(function () {
        showArchiveProject = false;
        notifications.danger(archive ? $LL.projectArchiveError() : $LL.projectRestoreError());
      });
  }

  function handleCreateProject(_created?: unknown) {
    getProjects();
    toggleCreateProject();
  }

  function handleProjectUpdate() {
    getProjects();
    showUpdateProject = false;
  }

  function handleProjectRemove() {
    xfetch(`${apiPrefix}/projects/${removeProjectId}`, {
      method: 'DELETE',
    })
      .then(function () {
        toggleRemoveProject(null)();
        notifications.success($LL.projectRemoveSuccess());
        getProjects();
      })
      .catch(function () {
        notifications.danger($LL.projectRemoveError());
      });
  }

  function toggleCreateProject() {
    showAddProject = !showAddProject;
  }

  const toggleUpdateProject = (project: Project) => () => {
    updateProject = project;
    showUpdateProject = !showUpdateProject;
  };

  const toggleRemoveProject = (projectId: string | null) => () => {
    showRemoveProject = !showRemoveProject;
    removeProjectId = projectId;
  };

  let isAdmin = $derived(validateUserIsAdmin($user));

  // Check if a scope is set (not global)
  let hasScopeSet = $derived(
    Boolean(organizationId?.trim()) || Boolean(teamId?.trim()) || Boolean(departmentId?.trim()),
  );

  // Only allow create button if user has permissions AND a scope is set
  let canCreateProject = $derived((isAdmin || isEntityAdmin) && hasScopeSet);

  // a new project can be filled from Jira by those who make it, once its owner is subscribed, which global admins
  // needn't wait for. Not from the admin page, where a project is made for someone else.
  const jiraImport = $derived(
    isAdminPage || !AppConfig.FeatureProject || !canCreateProject
      ? undefined
      : !AppConfig.SubscriptionsEnabled || subscribed || isAdmin
        ? ('available' as const)
        : ('subscribe' as const),
  );

  // a team page also lists the organization and department projects the team takes part in
  const canManage = (project: Project) => (isAdmin || isEntityAdmin) && (!teamId || project.teamId === teamId);

  function getProjectScope(project: Project): string {
    if (project.teamId) return $LL.team();
    if (project.departmentId) return $LL.department();
    if (project.organizationId) return $LL.organization();
    return $LL.projectScopeGlobal();
  }

  function getScopeLink(project: Project): string | null {
    if (isAdminPage) {
      if (project.teamId) return `${appRoutes.adminTeams}/${project.teamId}`;
      if (project.departmentId)
        return `${appRoutes.adminOrganizations}/${project.ownerOrganizationId}/department/${project.departmentId}`;
      if (project.organizationId) return `${appRoutes.adminOrganizations}/${project.organizationId}`;
    } else {
      if (project.teamId) return `${appRoutes.teams}/${project.teamId}`;
      if (project.departmentId)
        return `${appRoutes.organization}/${project.organizationId}/department/${project.departmentId}`;
      if (project.organizationId) return `${appRoutes.organization}/${project.organizationId}`;
    }

    return null;
  }

  function formatDate(dateString: string): string {
    if (!dateString) return '';
    return new Date(dateString).toLocaleDateString();
  }
</script>

<div class="w-full">
  <TableContainer>
    <TableNav
      title={$LL.projects()}
      createBtnEnabled={canCreateProject}
      createBtnText={$LL.projectCreate()}
      createButtonHandler={toggleCreateProject}
      createBtnTestId="project-create"
    />
    {#if workloadLink && isEntityAdmin && !isAdminPage}
      <div class="px-4 pb-3">
        <a
          class="font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href={workloadLink}
          data-testid="project-workload-link"
        >
          {$LL.workloadView()}
        </a>
      </div>
    {/if}
    {#if !isAdminPage}
      <div class="flex flex-wrap gap-x-6 gap-y-1 px-4 pb-3 text-sm text-gray-700 dark:text-gray-300">
        <label class="flex items-center gap-2">
          <input
            type="checkbox"
            checked={showFavorites}
            onchange={handleShowFavorites}
            data-testid="project-show-favorites"
          />
          {$LL.projectFavoritesOnly()}
        </label>
        <label class="flex items-center gap-2">
          <input
            type="checkbox"
            checked={showArchived}
            onchange={handleShowArchived}
            data-testid="project-show-archived"
          />
          {$LL.projectShowArchived()}
        </label>
      </div>
    {/if}
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.projectKey()}</HeadCol>
          <HeadCol>{$LL.name()}</HeadCol>
          <HeadCol>{$LL.description()}</HeadCol>
          {#if isAdmin && !teamId && !organizationId && !departmentId}
            <HeadCol>{$LL.scope()}</HeadCol>
          {/if}
          <HeadCol>{$LL.createdAt()}</HeadCol>
          <HeadCol type="action">
            <span class="sr-only">{$LL.actions()}</span>
          </HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each projects as project, i}
            <TableRow itemIndex={i}>
              <RowCol>
                <div class="font-medium text-gray-900 dark:text-gray-200">
                  <ProjectKeyTag
                    projectKey={project.projectKey}
                    color={project.color}
                    logo={logoSrc(`/api/projects/${project.id}`, project.logoVersion)}
                  />
                </div>
              </RowCol>
              <RowCol>
                <div class="flex flex-wrap items-center gap-y-1 font-medium text-gray-900 dark:text-gray-200">
                  {#if !isAdminPage}
                    <ProjectFavoriteButton
                      {xfetch}
                      {notifications}
                      projectId={project.id}
                      projectName={project.name}
                      favorite={project.isFavorite ?? false}
                      onChange={() => getProjects()}
                    />
                  {/if}
                  <span data-testid="project-name">{project.name}</span>
                  {#if project.archivedAt}
                    <Badge label={$LL.projectArchived()} color="indigo" testId="project-archived" class="ms-2" />
                  {/if}
                  {#if project.health}
                    <RoadmapHealthBadge health={project.health} class="ms-2" />
                  {/if}
                  {#if !project.teamId}
                    <Badge
                      label={project.isPublic ? $LL.projectPublic() : $LL.projectPrivate()}
                      color={project.isPublic ? 'green' : 'gray'}
                      testId="project-visibility"
                      class="ms-2"
                    />
                  {/if}
                </div>
              </RowCol>
              <RowCol>
                <span data-testid="project-description" class="text-gray-600 dark:text-gray-400">
                  {project.description || '-'}
                </span>
              </RowCol>
              {#if isAdmin && !teamId && !organizationId && !departmentId}
                <RowCol>
                  {#if getScopeLink(project)}
                    <a
                      href={getScopeLink(project)}
                      data-testid="project-scope"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200 hover:bg-blue-200 dark:hover:bg-blue-800 transition-colors duration-150"
                    >
                      {getProjectScope(project)}
                    </a>
                  {:else}
                    <span
                      data-testid="project-scope"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-gray-100 text-gray-800 dark:bg-gray-900 dark:text-gray-200"
                    >
                      {getProjectScope(project)}
                    </span>
                  {/if}
                  {#if project.ownerName}
                    <div class="mt-1 text-sm text-gray-700 dark:text-gray-300" data-testid="project-owner">
                      {project.ownerName}
                      {#if project.ownerOrganizationName && !(project.organizationId && !project.teamId && !project.departmentId)}
                        <span class="text-gray-500 dark:text-gray-400">({project.ownerOrganizationName})</span>
                      {/if}
                    </div>
                  {/if}
                </RowCol>
              {/if}
              <RowCol>
                <span data-testid="project-created-at" class="text-sm text-gray-500 dark:text-gray-400">
                  {formatDate(project.createdAt)}
                </span>
              </RowCol>
              <RowCol type="action">
                <CrudActions
                  detailsLink={`${appRoutes.projects}/${project.id}`}
                  detailsLinkText={$LL.projectView()}
                  editBtnEnabled={canManage(project)}
                  editBtnClickHandler={toggleUpdateProject(project)}
                  deleteBtnEnabled={canManage(project)}
                  deleteBtnClickHandler={toggleRemoveProject(project.id)}
                >
                  {#if canManage(project) && !isAdminPage}
                    {#if project.archivedAt}
                      <button
                        onclick={() => setProjectArchived(project.id, false)}
                        class="hover:text-blue-500"
                        data-testid="project-restore"
                      >
                        <span class="sr-only">{$LL.projectRestore()}</span>
                        <ArchiveRestore />
                      </button>
                    {:else}
                      <button
                        onclick={toggleArchiveProject(project.id)}
                        class="hover:text-amber-500"
                        data-testid="project-archive"
                      >
                        <span class="sr-only">{$LL.projectArchive()}</span>
                        <Archive />
                      </button>
                    {/if}
                  {/if}
                </CrudActions>
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
    <TableFooter
      bind:current={projectsPage}
      num_items={projectCount}
      per_page={projectsPageLimit}
      on:navigate={changePage}
    />
  </TableContainer>

  {#if showAddProject}
    <CreateProject
      toggleCreate={toggleCreateProject}
      handleCreate={handleCreateProject}
      {jiraImport}
      templatesAvailable={!AppConfig.SubscriptionsEnabled || subscribed || isAdmin}
      {router}
      {organizationId}
      {departmentId}
      {teamId}
      {apiPrefix}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if showUpdateProject}
    <CreateProject
      toggleUpdate={toggleUpdateProject({} as Project)}
      handleUpdate={handleProjectUpdate}
      projectId={updateProject.id}
      projectKey={updateProject.projectKey}
      projectName={updateProject.name}
      color={updateProject.color}
      description={updateProject.description}
      organizationId={updateProject.organizationId || organizationId}
      departmentId={updateProject.departmentId || departmentId}
      teamId={updateProject.teamId || teamId}
      isPublic={updateProject.isPublic}
      {apiPrefix}
      {xfetch}
      {notifications}
    />
  {/if}

  {#if showArchiveProject}
    <DeleteConfirmation
      toggleDelete={toggleArchiveProject(null)}
      handleDelete={() => setProjectArchived(archiveProjectId, true)}
      permanent={false}
      ariaLabel={$LL.projectArchive()}
      confirmText={$LL.projectArchiveConfirmText()}
      confirmBtnText={$LL.projectArchive()}
    />
  {/if}

  {#if showRemoveProject}
    <DeleteConfirmation
      toggleDelete={toggleRemoveProject(null)}
      handleDelete={handleProjectRemove}
      permanent={true}
      confirmText={$LL.removeProjectConfirmText()}
      confirmBtnText={$LL.removeProject()}
    />
  {/if}
</div>
