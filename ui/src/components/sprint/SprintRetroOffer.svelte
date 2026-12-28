<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import ProjectRetroCreate from './ProjectRetroCreate.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { Sprint } from '../../types/sprint';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    router: { route: (path: string) => void };
    /** the sprint just completed */
    sprint: Sprint;
    toggleClose: () => void;
  }

  let { xfetch, notifications, router, sprint, toggleClose }: Props = $props();

  let starting = $state(false);
</script>

{#if starting}
  <ProjectRetroCreate
    projectId={sprint.projectId}
    sprintId={sprint.id}
    {toggleClose}
    {xfetch}
    {notifications}
    {router}
  />
{:else}
  <Modal closeModal={toggleClose} ariaLabel={$LL.sprintRetroStart()}>
    <div class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="sprint-retro-offer">
      <p class="text-lg font-semibold">{$LL.sprintRetroOffer({ name: sprint.name })}</p>
      <div class="flex justify-end gap-2">
        <HollowButton onClick={toggleClose}>{$LL.sprintRetroLater()}</HollowButton>
        <SolidButton onClick={() => (starting = true)} testid="sprint-retro-offer-start">
          {$LL.sprintRetroStart()}
        </SolidButton>
      </div>
    </div>
  </Modal>
{/if}
