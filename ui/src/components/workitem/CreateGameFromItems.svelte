<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import CreatePokerGame from '../poker/CreatePokerGame.svelte';
  import ItemPicker from './ItemPicker.svelte';
  import { gameMaxItems } from './gameItems';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ProjectTeam } from '../../types/project';
  import type { WorkItem } from '../../types/workitem';

  interface Props {
    /** the items to choose from */
    items: WorkItem[];
    /** the IDs chosen to begin with */
    initial: string[];
    /** a suggested name for the game */
    gameName: string;
    projectId: string;
    toggleClose: () => void;
    router: any;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { items, initial, gameName, projectId, toggleClose, router, xfetch, notifications }: Props = $props();

  const projectPrefix = $derived(`/api/projects/${projectId}`);

  let selected = $state<string[]>(untrack(() => initial));
  let teams = $state<ProjectTeam[]>([]);
  let projectTeamId = $state('');

  // organization and department projects offer their teams when creating a session
  onMount(async () => {
    try {
      const project = (await xfetch(projectPrefix).then(res => res.json())).data;
      projectTeamId = project.teamId ?? '';
      if (project.teamId || !(project.organizationId || project.departmentId)) {
        return;
      }
      const result = await xfetch(`${projectPrefix}/teams`).then(res => res.json());
      teams = (result.data as ProjectTeam[]).filter(team => team.canUse);
    } catch {
      notifications.danger($LL.projectTeamsError());
    }
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.gameFromItemsCreate()} widthClasses="md:w-2/3 xl:w-1/2">
  <h2 class="mb-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">{$LL.gameFromItemsCreate()}</h2>
  <p class="mb-4 text-sm text-gray-600 dark:text-gray-400">{$LL.gameItemsNotice()}</p>
  <div class="mb-4">
    <ItemPicker {items} {selected} max={gameMaxItems} onChange={ids => (selected = ids)} />
  </div>
  <CreatePokerGame
    apiPrefix={projectPrefix}
    scope="project"
    projectTeams={teams}
    teamId={projectTeamId}
    workItemIds={selected}
    name={gameName}
    {notifications}
    {router}
    {xfetch}
  />
</Modal>
