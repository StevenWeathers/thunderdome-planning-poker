<script lang="ts">
  import { onMount } from 'svelte';
  import { Circle, CircleCheck } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import OverviewCard from './OverviewCard.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { AppConfig, appRoutes } from '../../config';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OrganizationSetup } from '../../types/organization';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
    subscribed: boolean;
  }

  let { xfetch, notifications, organizationId, subscribed }: Props = $props();

  let setup: OrganizationSetup | undefined = $state.raw();

  const endpoint = $derived(`/api/organizations/${organizationId}/setup-checklist`);
  const orgRoute = $derived(`${appRoutes.organization}/${organizationId}`);

  // a step of a feature the organization can't use isn't one it has left to do
  const steps = $derived(
    setup
      ? [
          { title: $LL.organizationSetupDepartments(), page: 'departments', done: setup.departments, shown: true },
          { title: $LL.organizationSetupTeams(), page: 'teams', done: setup.teams, shown: true },
          { title: $LL.organizationSetupInvites(), page: 'users', done: setup.invites, shown: true },
          {
            title: $LL.organizationSetupSSO(),
            page: 'settings',
            done: setup.sso,
            shown: AppConfig.OrgSSOEnabled && (!AppConfig.SubscriptionsEnabled || subscribed),
          },
          { title: $LL.organizationSetupRoles(), page: 'roles', done: setup.roles, shown: setup.structureEnabled },
        ].filter(step => step.shown)
      : [],
  );
  const done = $derived(steps.filter(step => step.done).length);

  function dismiss() {
    xfetch(endpoint, { method: 'DELETE' })
      .then(() => {
        setup = undefined;
      })
      .catch(() => {
        notifications.danger($LL.organizationSetupDismissError());
      });
  }

  onMount(() => {
    xfetch(endpoint)
      .then(res => res.json())
      .then(result => {
        setup = result.data;
      })
      .catch(() => {
        notifications.danger($LL.organizationSetupError());
      });
  });
</script>

{#if setup && !setup.dismissed && done < steps.length}
  <OverviewCard id="organization-setup" title={$LL.organizationSetupTitle()}>
    <p class="mb-3 text-sm text-gray-600 dark:text-gray-400">
      {$LL.organizationSetupProgress({ done, total: steps.length })}
    </p>
    <ul class="mb-3 space-y-2">
      {#each steps as step (step.page)}
        <li class="flex items-center gap-2">
          {#if step.done}
            <CircleCheck class="w-5 h-5 shrink-0 text-green-600 dark:text-green-400" aria-hidden="true" />
            <span class="sr-only">{$LL.organizationSetupDone()}:</span>
          {:else}
            <Circle class="w-5 h-5 shrink-0 text-gray-400" aria-hidden="true" />
            <span class="sr-only">{$LL.organizationSetupToDo()}:</span>
          {/if}
          <a href="{orgRoute}/{step.page}" class="font-semibold text-blue-600 dark:text-sky-400 hover:underline">
            {step.title}
          </a>
        </li>
      {/each}
    </ul>
    <div class="text-end">
      <HollowButton onClick={dismiss} color="blue" testid="organization-setup-dismiss">
        {$LL.organizationSetupDismiss()}
      </HollowButton>
    </div>
  </OverviewCard>
{/if}
