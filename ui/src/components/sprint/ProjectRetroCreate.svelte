<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import CreateRetro from '../retro/CreateRetro.svelte';
  import { loadSessionTeams, type SessionProject } from '../project/projectSessions';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectTeam } from '../../types/project';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: { route: (path: string) => void };
    projectId: string;
    /** the sprint the retro starts out being of */
    sprintId: string;
    toggleClose: () => void;
  }

  let { xfetch, notifications, router, projectId, sprintId, toggleClose }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let project = $state<SessionProject>();
  let teams = $state<ProjectTeam[]>([]);

  onMount(() => {
    xfetch(projectPrefix)
      .then(res => res.json())
      .then(async result => {
        // the form picks the sprint's team as it opens, so the teams have to be there
        teams = await loadSessionTeams(xfetch, projectPrefix, result.data).catch(() => {
          notifications.danger($LL.projectTeamsError());
          return [];
        });
        project = result.data;
      })
      .catch(() => notifications.danger($LL.projectGetError()));
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.sprintRetroStart()}>
  {#if project}
    <CreateRetro
      apiPrefix={projectPrefix}
      scope="project"
      projectTeams={teams}
      teamId={project.teamId ?? ''}
      {projectId}
      {sprintId}
      {notifications}
      {router}
      {xfetch}
    />
  {/if}
</Modal>
